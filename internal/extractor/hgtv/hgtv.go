// Package hgtv — экстрактор HGTV hgtv.com (1-to-1 аналог yt_dlp/extractor/hgtv.py).
package hgtv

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

func (e *Extractor) Name() string { return "hgtv" }

func (e *Extractor) Domains() []string {
	return []string{"hgtv.com", "www.hgtv.com", "watch.hgtv.com"}
}

var reHGTVPath = regexp.MustCompile(`/videos?/[^?#]+`)
var reHGTVConfig = regexp.MustCompile(`type=["']text/x-config["'][^>]*>(\{.*?\})</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHGTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка HGTV: %w", err)
	}
	m := reHGTVConfig.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("конфигурация плеера HGTV не найдена на %s", u)
	}
	return ParseConfigJSON(m[1], u.String())
}

type hgtvConfig struct {
	Channels []struct {
		Videos []struct {
			ID          string  `json:"nlvid"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Length      float64 `json:"length"`
			Thumbnail   string  `json:"thumbnailUrl"`
			ReleaseURL  string  `json:"releaseUrl"`
		} `json:"videos"`
	} `json:"channels"`
}

// ParseConfigJSON разбирает x-config JSON видеоплеера HGTV.
func ParseConfigJSON(data []byte, pageURL string) (*model.VideoInfo, error) {
	var cfg hgtvConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON HGTV: %w", err)
	}
	for _, ch := range cfg.Channels {
		for _, v := range ch.Videos {
			if v.ReleaseURL == "" {
				continue
			}
			return &model.VideoInfo{
				ID:          v.ID,
				Title:       v.Title,
				Description: v.Description,
				Duration:    v.Length,
				Thumbnail:   v.Thumbnail,
				Uploader:    "HGTV",
				URL:         pageURL,
				WebpageURL:  pageURL,
				Extractor:   "hgtv",
				Formats: []model.Format{{
					ID:       "hls",
					URL:      v.ReleaseURL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				}},
			}, nil
		}
	}
	return nil, fmt.Errorf("видео HGTV не найдены")
}
