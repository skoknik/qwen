package utils

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestMatchFilterCompoundAndOrRegex(t *testing.T) {
	info := &model.VideoInfo{
		ID:         "abc123",
		Title:      "Pure Go 1.27 Video Downloader",
		Duration:   420,
		ViewCount:  15000,
		IsLive:     false,
		UploadDate: "20251201",
		Uploader:   "GopherTV",
	}

	mf, err := CompileMatchFilter("duration < 600 & !is_live & view_count >= 1000 & title *= 'Pure Go'")
	if err != nil {
		t.Fatalf("CompileMatchFilter failed: %v", err)
	}
	if ok, reason := mf.Match(info); !ok {
		t.Fatalf("expected match, got rejection: %s", reason)
	}

	mfFail, err := CompileMatchFilter("duration < 300 & !is_live")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := mfFail.Match(info); ok {
		t.Fatalf("expected duration < 300 to reject 420s video")
	}

	mfOr, err := CompileMatchFilter("is_live | title ~= '^Pure Go 1\\.[0-9]+'")
	if err != nil {
		t.Fatal(err)
	}
	if ok, reason := mfOr.Match(info); !ok {
		t.Fatalf("expected OR regex branch to match, got %s", reason)
	}
}

func TestMatchFilterOptionalQuestionMark(t *testing.T) {
	info := &model.VideoInfo{ID: "x", Title: "No duration"}
	mfStrict, err := CompileMatchFilter("duration < 600")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := mfStrict.Match(info); ok {
		t.Fatalf("expected strict missing field to fail")
	}

	mfOpt, err := CompileMatchFilter("duration <? 600")
	if err != nil {
		t.Fatal(err)
	}
	if ok, reason := mfOpt.Match(info); !ok {
		t.Fatalf("expected optional <? to pass when duration missing, got %s", reason)
	}
}
