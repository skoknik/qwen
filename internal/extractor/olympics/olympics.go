// Package olympics — экстрактор Olympics.com olympics.com (1-to-1 аналог yt_dlp/extractor/olympics.py).
package olympics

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

func (e *Extractor) Name() string { return "olympics" }

func (e *Extractor) Domains() []string {
	return []string{"olympics.com", "www.olympics.com"}
}

var reOlympicsSlug = regexp.MustCompile(`/(?:video|original-series/episode)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOlympicsSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOlympicsSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Olympics из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Olympics page: %w", err)
	}
	return ParseVideoHTML(htmlDoc, slug, u.String())
}

var reOlympicsJSON = regexp.MustCompile(`<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)

type olympicsNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string  `json:"id"`
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				StreamURL   string  `json:"streamUrl"`
				Thumbnail   string  `json:"thumbnail"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseVideoHTML разбирает __NEXT_DATA__ видеостраницы Olympics.com.
func ParseVideoHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reOlympicsJSON.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ Olympics %s не найден", fallbackID)
	}
	var nd olympicsNextData
	if err := json.Unmarshal([]byte(m[1]), &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON Olympics: %w", err)
	}
	v := nd.Props.PageProps.Video
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток Olympics %s не найден", fallbackID)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		Uploader:    "Olympics",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "olympics",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
