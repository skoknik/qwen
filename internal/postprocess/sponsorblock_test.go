package postprocess

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

func TestSponsorBlockPP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/skipSegments" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("videoID") != "dQw4w9WgXcQ" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`[
			{"category":"sponsor","actionType":"skip","segment":[10.5,42.0],"UUID":"u1"},
			{"category":"outro","actionType":"skip","segment":[200.0,212.5],"UUID":"u2"}
		]`))
	}))
	defer srv.Close()

	pp := NewSponsorBlockPP(utils.NewClient(), []string{"sponsor", "outro"})
	pp.APIBase = srv.URL

	info := &model.VideoInfo{ID: "dQw4w9WgXcQ"}
	if _, _, err := pp.Run(context.Background(), "video.mp4", info); err != nil {
		t.Fatalf("SponsorBlock Run: %v", err)
	}
	if len(info.Chapters) != 2 {
		t.Fatalf("ожидалось 2 главы, получено %d", len(info.Chapters))
	}
	if info.Chapters[0].Title != "[SponsorBlock]: Sponsor" || info.Chapters[0].StartTime != 10.5 {
		t.Fatalf("неожиданная глава: %+v", info.Chapters[0])
	}
}
