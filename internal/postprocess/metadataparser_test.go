package postprocess

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestMetadataParserPP(t *testing.T) {
	pp, err := NewMetadataParserPP([]string{
		`title:%(artist)s - %(title)s`,
		`description:Year:\s*(?P<upload_date>\d{4})`,
	})
	if err != nil {
		t.Fatalf("NewMetadataParserPP: %v", err)
	}
	info := &model.VideoInfo{
		Title:       "Daft Punk - Harder Better Faster Stronger",
		Description: "Classic track. Year: 2001",
	}
	pp.Apply(info)

	if info.Uploader != "Daft Punk" {
		t.Fatalf("Uploader = %q, want Daft Punk", info.Uploader)
	}
	if info.Title != "Harder Better Faster Stronger" {
		t.Fatalf("Title = %q", info.Title)
	}
	if info.UploadDate != "2001" {
		t.Fatalf("UploadDate = %q, want 2001", info.UploadDate)
	}
}
