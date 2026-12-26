// Package nobelprize — экстрактор NobelPrize.org nobelprize.org (1-to-1 аналог yt_dlp/extractor/nobelprize.py).
package nobelprize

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

func (e *Extractor) Name() string { return "nobelprize" }

func (e *Extractor) Domains() []string {
	return []string{"nobelprize.org", "www.nobelprize.org"}
}

var (
	reNobelPath = regexp.MustCompile(`/(?:prizes|mediaplayer)/`)
	reNobelCfg  = regexp.MustCompile(`(?s)config\s*=\s*(\{.*?"media".*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNobelPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("NobelPrize HTML: %w", err)
	}
	m := reNobelCfg.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("конфигурация медиа NobelPrize не найдена на %s", u)
	}
	return ParseMediaJSON(m[1], "nobel", u.String())
}

type nobelMedia struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Media       []struct {
		Src    string `json:"src"`
		Type   string `json:"type"`
		Height int    `json:"height"`
	} `json:"media"`
}

// ParseMediaJSON разбирает JSON видеоплеера NobelPrize.org.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var nm nobelMedia
	if err := json.Unmarshal(data, &nm); err != nil {
		return nil, fmt.Errorf("разбор JSON NobelPrize: %w", err)
	}
	id := nm.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       nm.Title,
		Description: nm.Description,
		Duration:    nm.Duration,
		Thumbnail:   nm.Poster,
		Uploader:    "Nobel Prize",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nobelprize",
	}
	for i, m := range nm.Media {
		if m.Src == "" {
			continue
		}
		proto := "https"
		manifest := ""
		if m.Type == "application/x-mpegURL" {
			proto = "m3u8"
			manifest = m.Src
		}
		q := m.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("m-%d", i), URL: m.Src, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Height: m.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NobelPrize %s не найдены", id)
	}
	return info, nil
}
