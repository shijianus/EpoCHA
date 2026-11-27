package eval_test

import (
	"bytes"
	"context"
	"github.com/shijianus/EpoCHA/internal/eval"
	"github.com/shijianus/EpoCHA/internal/generator"
	"testing"
)

func TestV3ScoringMatchesProductionVerifierAcrossSubstitutions(t *testing.T) {
	g, err := generator.NewTextImageV3(bytes.Repeat([]byte{17}, 32))
	if err != nil {
		t.Fatal(err)
	}
	seed := []byte("independent-production-parity-test")
	stream, _ := eval.NewDeterministic(seed)
	want, err := generator.TextImageV3AnswerFrom(stream)
	if err != nil {
		t.Fatal(err)
	}
	stream, _ = eval.NewDeterministic(seed)
	q, err := g.Generate(context.Background(), generator.Params{Difficulty: 1, Lang: "zh-CN"}, stream)
	if err != nil {
		t.Fatal(err)
	}
	candidates := []string{want, "", want[:5], want + "A", "A B C D E F"}
	for i := 0; i < len(want); i++ {
		for _, c := range generator.TextImageCharset {
			b := []byte(want)
			b[i] = byte(c)
			candidates = append(candidates, string(b))
			b[(i+1)%6] = 'A'
			if b[(i+1)%6] == want[(i+1)%6] {
				b[(i+1)%6] = 'B'
			}
			candidates = append(candidates, string(b))
		}
	}
	for _, answer := range candidates {
		canon, ok := g.NormalizeAnswer(answer)
		accepted := ok && g.Verify(q.Verifier, canon)
		m, err := eval.Score([]eval.Sample{{File: "x", Answer: want, Generator: g.ID(), Version: g.Version()}}, []eval.Prediction{{File: "x", Text: answer}}, g.NormalizeAnswer)
		if err != nil || (m.ProductionAccepted == 1) != accepted {
			t.Fatalf("score diverged from production for %q: %+v err=%v", answer, m, err)
		}
	}
}
