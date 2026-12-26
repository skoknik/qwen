package utils

import "testing"

func TestJsRuntimeVersionComparisonAndNames(t *testing.T) {
	if compareVersionTuples([]int{2, 1, 0}, []int{2, 0, 0}) <= 0 {
		t.Fatalf("expected 2.1.0 > 2.0.0")
	}
	if compareVersionTuples([]int{18, 0, 0}, []int{20, 0, 0}) >= 0 {
		t.Fatalf("expected 18.0.0 < 20.0.0")
	}
	if got := DetermineRuntimePath("/custom/deno", "deno"); got != "/custom/deno" {
		t.Fatalf("expected explicit path, got %q", got)
	}
	var (
		_ JsRuntime = &DenoJsRuntime{}
		_ JsRuntime = &BunJsRuntime{}
		_ JsRuntime = &NodeJsRuntime{}
		_ JsRuntime = &QuickJsRuntime{}
	)
}
