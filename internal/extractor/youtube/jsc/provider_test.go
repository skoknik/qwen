package jsc

import (
	"context"
	"testing"
)

type stubProvider struct {
	name      string
	available bool
	types     []ChallengeType
	solveFn   func(reqs []ChallengeRequest) []ProviderResponse
	closed    bool
}

func (s *stubProvider) Name() string                    { return s.name }
func (s *stubProvider) Version() string                 { return "0.1.0" }
func (s *stubProvider) BugReportLocation() string       { return "https://example.com/issues" }
func (s *stubProvider) SupportedTypes() []ChallengeType { return s.types }
func (s *stubProvider) IsAvailable() bool               { return s.available }
func (s *stubProvider) Close() error                    { s.closed = true; return nil }
func (s *stubProvider) BulkSolve(_ context.Context, reqs []ChallengeRequest) []ProviderResponse {
	return s.solveFn(reqs)
}

func TestRegistryPreferenceAndFallback(t *testing.T) {
	reg := NewRegistry()
	var order []string

	low := &stubProvider{
		name:      "low",
		available: true,
		types:     []ChallengeType{ChallengeTypeN},
		solveFn: func(reqs []ChallengeRequest) []ProviderResponse {
			order = append(order, "low")
			return []ProviderResponse{{
				Request: reqs[0],
				Response: &ChallengeResponse{
					Type:    ChallengeTypeN,
					Results: map[string]string{"abc": "solved-by-low"},
				},
			}}
		},
	}
	highFailing := &stubProvider{
		name:      "high",
		available: true,
		types:     []ChallengeType{ChallengeTypeN},
		solveFn: func(reqs []ChallengeRequest) []ProviderResponse {
			order = append(order, "high")
			return []ProviderResponse{{
				Request: reqs[0],
				Error:   &ProviderError{Message: "temporary failure", Expected: true},
			}}
		},
	}

	reg.RegisterProvider(low)
	reg.RegisterProvider(highFailing)
	reg.RegisterPreference("high", func(_ Provider, _ []ChallengeRequest) int { return 100 })
	reg.RegisterPreference("low", func(_ Provider, _ []ChallengeRequest) int { return 10 })

	res := reg.Solve(context.Background(), []ChallengeRequest{{
		Type:    ChallengeTypeN,
		VideoID: "dQw4w9WgXcQ",
		Input:   ChallengeInput{PlayerURL: "https://youtube.com/s/player/1/base.js", Challenges: []string{"abc"}},
	}})

	if len(res) != 1 || res[0].Error != nil || res[0].Response == nil {
		t.Fatalf("expected fallback to succeed, got %+v", res)
	}
	if got := res[0].Response.Results["abc"]; got != "solved-by-low" {
		t.Fatalf("unexpected solved value: %q", got)
	}
	if len(order) != 2 || order[0] != "high" || order[1] != "low" {
		t.Fatalf("expected order [high low], got %v", order)
	}
	if err := reg.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if !low.closed || !highFailing.closed {
		t.Fatalf("expected both providers to be closed")
	}
}

func TestJSInterpProviderSolvesNAndSig(t *testing.T) {
	playerJS := `
var decodeN = function(a) { var b = a.split(""); b.reverse(); return b.join(""); };
c && d.set("alr", "yes"); a.get("n"))&&(b=decodeN(b));
function decodeSig(a) { a = a.split(""); a.reverse(); a.splice(0, 1); return a.join(""); }
var m=decodeSig(decodeURIComponent(h.s));
`
	prov := NewJSInterpProvider(func(_ context.Context, _, _ string) (string, error) {
		return playerJS, nil
	})
	reg := NewRegistry()
	reg.RegisterProvider(prov)

	res := reg.Solve(context.Background(), []ChallengeRequest{
		{
			Type:    ChallengeTypeN,
			VideoID: "vid1",
			Input:   ChallengeInput{PlayerURL: "https://yt/base.js", Challenges: []string{"abcd"}},
		},
		{
			Type:    ChallengeTypeSig,
			VideoID: "vid1",
			Input:   ChallengeInput{PlayerURL: "https://yt/base.js", Challenges: []string{"12345"}},
		},
	})

	if len(res) != 2 {
		t.Fatalf("expected 2 responses, got %d", len(res))
	}
	if res[0].Error != nil || res[0].Response.Results["abcd"] != "dcba" {
		t.Fatalf("unexpected N solve result: %+v", res[0])
	}
	if res[1].Error != nil || res[1].Response.Results["12345"] != "4321" {
		t.Fatalf("unexpected Sig solve result: %+v", res[1])
	}
}

func TestConfigArgsLookup(t *testing.T) {
	cfg := ConfigArgs{
		"youtubejsc-myprov": {
			"bin_path": {"/usr/local/bin/deno"},
		},
	}
	got := cfg.Get("myprov", "bin_path", []string{"/fallback"})
	if len(got) != 1 || got[0] != "/usr/local/bin/deno" {
		t.Fatalf("unexpected config arg: %v", got)
	}
	def := cfg.Get("other", "bin_path", []string{"/fallback"})
	if len(def) != 1 || def[0] != "/fallback" {
		t.Fatalf("expected fallback, got %v", def)
	}
}
