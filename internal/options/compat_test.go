package options

import "testing"

func TestParseCompatOptionsGroupsAndNegation(t *testing.T) {
	co := ParseCompatOptions("youtube-dl,-filename,-format-sort,custom-flag")
	if co.Has("filename") || co.Has("format-sort") {
		t.Fatalf("expected negated options to be disabled, got %v", co.List())
	}
	if !co.Has("list-formats") || !co.Has("no-live-chat") || !co.Has("custom-flag") {
		t.Fatalf("expected youtube-dl and custom-flag enabled, got %v", co.List())
	}

	allOff := ParseCompatOptions("all,-all")
	if len(allOff.List()) != 0 {
		t.Fatalf("expected empty compat options after all,-all, got %v", allOff.List())
	}
}

func TestParseUsePostprocessor(t *testing.T) {
	specs, err := ParseUsePostprocessor("SponsorBlock:categories=sponsor;when=after_move,XAttrMetadata")
	if err != nil {
		t.Fatalf("ParseUsePostprocessor failed: %v", err)
	}
	if len(specs) != 2 {
		t.Fatalf("expected 2 specs, got %d", len(specs))
	}
	if specs[0].Name != "SponsorBlock" || specs[0].Args["categories"] != "sponsor" || specs[0].Args["when"] != "after_move" {
		t.Fatalf("unexpected first spec: %+v", specs[0])
	}
	if specs[1].Name != "XAttrMetadata" || len(specs[1].Args) != 0 {
		t.Fatalf("unexpected second spec: %+v", specs[1])
	}
}
