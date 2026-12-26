// Package huya — экстрактор Huya Live / Huya Video huya.com (1-to-1 аналог yt_dlp/extractor/huya.py).
package huya

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "huya" }

func (e *Extractor) Domains() []string {
	return []string{"huya.com", "www.huya.com", "v.huya.com", "m.huya.com"}
}

var reHuyaID = regexp.MustCompile(`/(?:play/)?([A-Za-z0-9_-]+)(?:\.html)?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHuyaID.MatchString(u.Path) && u.Path != "/"
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHuyaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Huya из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Huya webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reHuyaStream = regexp.MustCompile(`hyPlayerConfig\s*=\s*(\{.*?\});`)

type huyaConfig struct {
	Title      string `json:"title"`
	Nick       string `json:"nick"`
	Screenshot string `json:"screenshot"`
	Streams    []struct {
		URL     string `json:"url"`
		Bitrate int    `json:"bitrate"`
		CDN     string `json:"cdn"`
	} `json:"streams"`
}

// ParseWebpage разбирает страницу Huya и JSON-конфиг плеера hyPlayerConfig.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		Title:      extractor.OGSearchTitle(htmlDoc),
		Thumbnail:  extractor.OGSearchThumbnail(htmlDoc),
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "huya",
	}
	if m := reHuyaStream.FindStringSubmatch(htmlDoc); m != nil {
		var cfg huyaConfig
		if err := json.Unmarshal([]byte(m[1]), &cfg); err == nil {
			if cfg.Title != "" {
				info.Title = cfg.Title
			}
			if cfg.Nick != "" {
				info.Uploader = cfg.Nick
			}
			if cfg.Screenshot != "" {
				info.Thumbnail = cfg.Screenshot
			}
			for i, s := range cfg.Streams {
				if s.URL == "" {
					continue
				}
				proto := "https"
				ext := "flv"
				if strings.Contains(s.URL, ".m3u8") {
					proto = "m3u8"
					ext = "mp4"
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("huya-%s-%d", s.CDN, i),
					URL:      s.URL,
					Ext:      ext,
					Protocol: proto,
					TBR:      float64(s.Bitrate),
					HasVideo: true,
					HasAudio: true,
					Quality:  10000 + s.Bitrate,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Huya %s не найдены", id)
	}
	return info, nil
}
