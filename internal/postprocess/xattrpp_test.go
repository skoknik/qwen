package postprocess

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestBuildXAttrMap(t *testing.T) {
	info := &model.VideoInfo{
		Title:      "Test Video",
		Uploader:   "Author",
		UploadDate: "20260101",
		WebpageURL: "https://example.com/v/1",
	}
	m := BuildXAttrMap(info)
	if m["user.dublincore.title"] != "Test Video" || m["user.xdg.referrer.url"] != "https://example.com/v/1" {
		t.Fatalf("неожиданные xattrs: %+v", m)
	}
}
