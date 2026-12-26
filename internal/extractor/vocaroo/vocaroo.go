// Package vocaroo — экстрактор Vocaroo vocaroo.com / voca.ro (1-to-1 аналог yt_dlp/extractor/vocaroo.py).
package vocaroo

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

func (e *Extractor) Name() string { return "vocaroo" }

func (e *Extractor) Domains() []string {
	return []string{"vocaroo.com", "www.vocaroo.com", "voca.ro", "old.vocaroo.com"}
}

var reVocarooID = regexp.MustCompile(`^/(?:i/|embed/|media_command\.php\?media=)?([a-zA-Z0-9]{10,16})/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVocarooID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVocarooID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Vocaroo из %s", u)
	}
	id := m[1]
	// Vocaroo отдаёт аудио напрямую по media1.vocaroo.com/mp3/<id> с Referer.
	_ = ctx
	_ = opts
	return BuildClipInfo(id, u.String()), nil
}

// BuildClipInfo формирует VideoInfo и прямой MP3-поток для записи Vocaroo.
func BuildClipInfo(id, pageURL string) *model.VideoInfo {
	host := "media1.vocaroo.com"
	if len(id) == 10 {
		host = "media.vocaroo.com"
	}
	mediaURL := fmt.Sprintf("https://%s/mp3/%s", host, id)
	return &model.VideoInfo{
		ID:         id,
		Title:      "Vocaroo video #" + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "vocaroo",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      mediaURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
			HTTPHeaders: map[string]string{
				"Referer": "https://vocaroo.com/",
			},
		}},
	}
}
