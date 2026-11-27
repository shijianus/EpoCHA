package eval

import (
	"encoding/json"
	"testing"
)

func TestProductionV3ToleranceRetainsFailureDenominator(t *testing.T) {
	ground := []Sample{}
	for _, f := range []string{"exact", "one", "two", "bad", "timeout", "missing"} {
		ground = append(ground, Sample{File: f, Answer: "ABCDEF", Generator: "text-image-v3", Version: "v3"})
	}
	pred := []Prediction{{File: "exact", Text: "ABCDEF"}, {File: "one", Text: "ABCDEG"}, {File: "two", Text: "ABCDGG"}, {File: "bad", Text: "ABC DE"}, {File: "timeout", Err: "timeout"}, {File: "unknown", Text: "ABCDEF"}}
	m, err := Score(ground, pred, func(s string) (string, bool) { return s, len(s) == 6 && s != "ABC DE" })
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(m)
	var raw map[string]any
	_ = json.Unmarshal(b, &raw)
	if raw["ProductionAccepted"] != float64(2) || raw["ProductionAccuracy"] != 2.0/6 {
		t.Fatalf("missing/wrong production scoring: %s", b)
	}
	if m.Exact != 1 || m.Total != 6 || m.Missing != 1 || m.ToolFailures != 1 || m.Unknown != 1 {
		t.Fatalf("counts=%+v", m)
	}
}

func TestProductionV3RejectsUnknownContract(t *testing.T) {
	_, err := Score([]Sample{{File: "a", Answer: "ABCDEF", Generator: "text-image-v3", Version: "future"}}, nil, nil)
	if err == nil {
		t.Fatal("unknown production contract accepted")
	}
}
