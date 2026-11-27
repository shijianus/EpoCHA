package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/shijianus/EpoCHA/internal/m4baseline/controls"
	"github.com/shijianus/EpoCHA/internal/pow"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCapacityReportIncludesP99AndErrorRate(t *testing.T) {
	s := newSummary()
	s.Flows = 2
	s.OK = 1
	s.Challenge = []time.Duration{time.Millisecond}
	var b strings.Builder
	s.print(&b, &options{})
	if !strings.Contains(b.String(), "p99=") || !strings.Contains(b.String(), "error_rate=50.00%") {
		t.Fatal(b.String())
	}
}

func TestCapacityFlowSolvesPublicQuestionAndSubmitsAnswer(t *testing.T) {
	var public []byte
	want := ""
	for _, f := range controls.All() {
		if f.Generator == "progressive-target-v1" {
			public = f.Public
			want = f.Answer
		}
	}
	p, err := pow.NewParams(pow.MinBits)
	if err != nil {
		t.Fatal(err)
	}
	verified := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/challenge":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "test", "mode": "pow_question", "question": json.RawMessage(public), "pow": map[string]any{"algo": p.Algo, "bits": p.Bits, "seed": base64.RawURLEncoding.EncodeToString(p.Seed)}})
		case "/api/redeem":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			valid, e := p.Verify(body["pow_nonce"])
			if e != nil || !valid || body["answer"] != want {
				t.Errorf("invalid public solution or PoW")
				http.Error(w, "bad", 400)
				return
			}
			_, _ = w.Write([]byte(`{"response":"test-response"}`))
		case "/siteverify":
			verified = true
			_, _ = w.Write([]byte(`{"success":true}`))
		}
	}))
	defer server.Close()
	c := &client{base: server.URL, http: server.Client()}
	_, stage, err := c.flow(context.Background(), "site", "secret")
	if err != nil || stage != "" || !verified {
		t.Fatalf("stage=%s err=%v verified=%v", stage, err, verified)
	}
}
