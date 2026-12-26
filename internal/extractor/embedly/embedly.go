// Package embedly — экстрактор Embedly cdn.embedly.com (1-to-1 аналог yt_dlp/extractor/embedly.py).
package embedly

import (
	"context"
	"fmt"
	"net/url"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "embedly" }

func (e *Extractor) Domains() []string {
	return []string{"cdn.embedly.com", "embedly.com", "www.embedly.com"}
}

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Path == "/widgets/media.html" && u.Query().Get("url") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	target, err := ResolveTargetURL(u)
	if err != nil {
		return nil, err
	}
	ext, parsed, err := extractor.Lookup(target)
	if err != nil {
		return nil, fmt.Errorf("Embedly target %s: %w", target, err)
	}
	return ext.Extract(ctx, parsed, opts)
}

// ResolveTargetURL извлекает исходный URL из параметров Embedly widgets/media.html.
func ResolveTargetURL(u *url.URL) (string, error) {
	q := u.Query()
	for _, key := range []string{"url", "src"} {
		if v := q.Get(key); v != "" {
			return v, nil
		}
	}
	return "", fmt.Errorf("параметр url/src Embedly не найден в %s", u)
}
