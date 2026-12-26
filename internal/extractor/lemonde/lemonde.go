// Package lemonde — экстрактор Le Monde lemonde.fr (1-to-1 аналог yt_dlp/extractor/lemonde.py).
package lemonde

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

func (e *Extractor) Name() string { return "lemonde" }

func (e *Extractor) Domains() []string {
	return []string{"lemonde.fr", "www.lemonde.fr"}
}

var reLeMondeID = regexp.MustCompile(`_(\d+)_\d+\.html`)
var reLeMondeJSON = regexp.MustCompile(`<script[^>]+type=["']application/ld\+json["'][^>]*>(\{[^<]*"VideoObject"[^<]*\})</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLeMondeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLeMondeID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Le Monde из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Le Monde: %w", err)
	}
	jm := reLeMondeJSON.FindSubmatch(page)
	if jm == nil {
		return nil, fmt.Errorf("JSON-LD видео Le Monde %s не найден", m[1])
	}
	return ParseVideoLDJSON(jm[1], m[1], u.String())
}

type lmLD struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnailUrl"`
	ContentURL  string `json:"contentUrl"`
}

// ParseVideoLDJSON разбирает JSON-LD VideoObject страницы Le Monde.
func ParseVideoLDJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v lmLD
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Le Monde: %w", err)
	}
	if v.ContentURL == "" {
		return nil, fmt.Errorf("поток Le Monde %s не найден", id)
	}
	proto := "https"
	if regexp.MustCompile(`\.m3u8`).MatchString(v.ContentURL) {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Name,
		Description: v.Description,
		Thumbnail:   v.Thumbnail,
		Uploader:    "Le Monde",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lemonde",
		Formats: []model.Format{{
			ID:       proto,
			URL:      v.ContentURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
