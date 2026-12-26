package builtin

import (
	"testing"
	"time"

	"github.com/godl/godl/internal/extractor/youtube/pot"
)

func TestBuiltinMemoryLRUPCPAndWebPoPCSP(t *testing.T) {
	cp := InitializeGlobalCache(64)
	if !cp.IsBuiltin() || MemoryLRUPreference(cp, pot.PoTokenRequest{}) != 10000 {
		t.Fatalf("unexpected MemoryLRUPCP properties")
	}
	cp.Store("k1", "dG9rZW4x", time.Now().Add(time.Hour).Unix())
	if v, ok := cp.Get("k1"); !ok || v != "dG9rZW4x" {
		t.Fatalf("expected cached token, got %q %v", v, ok)
	}

	var sp WebPoPCSP
	if !sp.IsBuiltin() {
		t.Fatalf("expected WebPoPCSP.IsBuiltin() == true")
	}
	spec := sp.GenerateCacheSpec(pot.PoTokenRequest{
		Context:            pot.ContextGVS,
		InternalClientName: "WEB",
		VisitorData:        "CgtxeXo",
	})
	if err := pot.ValidateCacheSpec(spec); err != nil {
		t.Fatalf("ValidateCacheSpec failed: %v", err)
	}
	cleaned, err := pot.CleanPoT("abc+def/ghi=")
	if err != nil || cleaned != "abc-def_ghi=" {
		t.Fatalf("CleanPoT unexpected: %q err=%v", cleaned, err)
	}
}
