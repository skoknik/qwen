package builtin

import (
	"testing"

	"github.com/godl/godl/internal/extractor/youtube/jsc/builtin/vendor"
)

func TestBuiltinJSCProvidersAndVendorHashes(t *testing.T) {
	if vendor.VERSION == "" || len(vendor.HASHES) != 6 {
		t.Fatalf("unexpected vendor info: version=%q hashes=%d", vendor.VERSION, len(vendor.HASHES))
	}

	d := NewDenoJCP(nil, nil)
	b := NewBunJCP(nil, nil)
	n := NewNodeJCP(nil, nil)
	q := NewQuickJSJCP(nil, nil)

	if d.Name() != "deno" || b.Name() != "bun" || n.Name() != "node" || q.Name() != "quickjs" {
		t.Fatalf("unexpected provider names: %s %s %s %s", d.Name(), b.Name(), n.Name(), q.Name())
	}
	if !(DenoPreference(d, nil) > BunPreference(b, nil) && BunPreference(b, nil) > NodePreference(n, nil) && NodePreference(n, nil) > QuickJSPreference(q, nil)) {
		t.Fatalf("unexpected builtin preference ordering")
	}
	if err := VerifyScriptHash("yt.solver.core.min.js", []byte("wrong")); err == nil {
		t.Fatalf("expected SHA-512 mismatch error")
	}
}
