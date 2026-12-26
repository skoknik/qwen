// Package motorsport — экстрактор Motorsport.com (1-to-1 аналог yt_dlp/extractor/motorsport.py).
package motorsport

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

func (e *Extractor) Name() string { return "motorsport" }

func (e *Extractor) Domains() []string {
	return []string{"motorsport.com", "www.motorsport.com", "motorsport.tv", "www.motorsport.tv"}
}

var reMSID = regexp.MustCompile(`/video/[^/?#]+/(\d+)/?`)
var reMSLD = regexp.MustCompile(`<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Motorsport из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Motorsport: %w", err)
	}
	lm := reMSLD.FindSubmatch(page)
	if lm == nil {
		return nil, fmt.Errorf("JSON-LD Motorsport %s не найден", id)
	}
	return ParseLDJSON(lm[1], id, u.String())
}

type msLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParseLDJSON разбирает JSON-LD VideoObject со страницы Motorsport.com.
func ParseLDJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc msLD
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Motorsport: %w", err)
	}
	if doc.ContentURL == "" {
		return nil, fmt.Errorf("поток Motorsport %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       doc.Name,
		Description: doc.Description,
		Thumbnail:   doc.ThumbnailURL,
		Uploader:    "Motorsport.com",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "motorsport",
		Formats: []model.Format{{
			ID:       "stream",
			URL:      doc.ContentURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
