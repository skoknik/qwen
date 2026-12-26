// Package testurl — диагностический экстрактор test:<extractor> (1-to-1 аналог yt_dlp/extractor/testurl.py).
package testurl

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "testurl" }

func (e *Extractor) Domains() []string {
	return []string{"test.godl.local"}
}

var reTestURL = regexp.MustCompile(`^test:([a-zA-Z0-9_]+)(?:_(\d+))?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTestURL.MatchString(u.String())
}

func (e *Extractor) Extract(_ context.Context, u *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	target, idx, err := ParseTestSpec(u.String())
	if err != nil {
		return nil, err
	}
	id := fmt.Sprintf("%s_%s", target, idx)
	return &model.VideoInfo{
		ID:         id,
		Title:      "Test URL for " + target,
		URL:        u.String(),
		WebpageURL: u.String(),
		Extractor:  "testurl",
		Formats: []model.Format{{
			ID:       "test-mp4",
			URL:      fmt.Sprintf("https://test.godl.local/%s/%s.mp4", url.PathEscape(target), url.PathEscape(idx)),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

// ParseTestSpec разбирает спецификацию вида test:youtube или test:youtube_2.
func ParseTestSpec(raw string) (string, string, error) {
	m := reTestURL.FindStringSubmatch(raw)
	if m == nil {
		return "", "", fmt.Errorf("некорректная test-ссылка %q", raw)
	}
	idx := m[2]
	if idx == "" {
		idx = "0"
	}
	return m[1], idx, nil
}
