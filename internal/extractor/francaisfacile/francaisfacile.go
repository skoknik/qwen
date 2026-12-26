// Package francaisfacile — экстрактор RFI Français Facile francaisfacile.rfi.fr (1-to-1 аналог yt_dlp/extractor/francaisfacile.py).
package francaisfacile

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "francaisfacile" }

func (e *Extractor) Domains() []string {
	return []string{"francaisfacile.rfi.fr", "savoirs.rfi.fr"}
}

var reFFPath = regexp.MustCompile(`/(?:fr|en)/(?:podcasts|actualite|comprendre-actualite)/([a-zA-Z0-9_/-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFFPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "francaisfacile"
	if m := reFFPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FrancaisFacile: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reFFData = regexp.MustCompile(`(?s)<script[^>]+data-media-source[^>]*>(\{.*?\})</script>`)

type ffMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Sources     []struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParsePageHTML разбирает встроенный JSON аудиовыпуска RFI Français Facile.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reFFData.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("медиа RFI Français Facile %s не найдено", id)
	}
	var media ffMedia
	if err := json.Unmarshal([]byte(m[1]), &media); err != nil {
		return nil, fmt.Errorf("разбор JSON FrancaisFacile: %w", err)
	}
	var formats []model.Format
	for i, s := range media.Sources {
		if s.URL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("rfi-%d", i),
			URL:      s.URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192 - i*32,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки FrancaisFacile %s не найдены", id)
	}
	title := media.Title
	if title == "" {
		title = "RFI Français Facile " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: media.Description,
		Duration:    media.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "francaisfacile",
		Formats:     formats,
	}, nil
}
