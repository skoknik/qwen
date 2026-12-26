// Package hrefli — экстрактор редиректа href.li (1-to-1 аналог yt_dlp/extractor/hrefli.py).
package hrefli

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "hrefli" }

func (e *Extractor) Domains() []string {
	return []string{"href.li"}
}

func (e *Extractor) Accept(u *url.URL) bool {
	return strings.HasPrefix(u.RawQuery, "http://") || strings.HasPrefix(u.RawQuery, "https://")
}

func (e *Extractor) Extract(_ context.Context, u *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	target, err := UnwrapRedirect(u)
	if err != nil {
		return nil, err
	}
	return &model.VideoInfo{
		ID:         target,
		Title:      "href.li redirect",
		URL:        target,
		WebpageURL: target,
		Extractor:  "hrefli",
		Formats: []model.Format{{
			ID:       "hrefli-redirect",
			URL:      target,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}

// UnwrapRedirect извлекает целевой URL из параметра запроса href.li.
func UnwrapRedirect(u *url.URL) (string, error) {
	target := strings.TrimSpace(u.RawQuery)
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		return "", fmt.Errorf("некорректный редирект href.li: %q", u.String())
	}
	return target, nil
}
