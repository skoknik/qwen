// Package japandiet — экстрактор Japan Diet WebTV (Парламент Японии) shugiintv.go.jp / webtv.sangiin.go.jp (1-to-1 аналог yt_dlp/extractor/japandiet.py).
package japandiet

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

func (e *Extractor) Name() string { return "japandiet" }

func (e *Extractor) Domains() []string {
	return []string{"shugiintv.go.jp", "www.shugiintv.go.jp", "webtv.sangiin.go.jp"}
}

var reDietPath = regexp.MustCompile(`/(?:jp|en|webtv)/(?:index\.php|detail\.php|library)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDietPath.MatchString(u.Path) || u.Query().Get("deli_id") != "" || u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("deli_id")
	if id == "" {
		id = u.Query().Get("id")
	}
	if id == "" {
		id = "diet"
	}
	apiURL := fmt.Sprintf("https://www.shugiintv.go.jp/api/deli/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("JapanDiet: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type dietVideo struct {
	Title       string  `json:"title"`
	Committee   string  `json:"committee"`
	Duration    float64 `json:"duration"`
	HLSManifest string  `json:"hlsManifest"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON заседания парламента Японии.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v dietVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON JapanDiet: %w", err)
	}
	var formats []model.Format
	if v.HLSManifest != "" {
		formats = append(formats, model.Format{
			ID:       "diet-hls",
			URL:      v.HLSManifest,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "diet-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки JapanDiet %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Japan Diet " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Committee,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "japandiet",
		Formats:    formats,
	}, nil
}
