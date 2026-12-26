// Package vimeo — экстрактор Vimeo (аналог yt_dlp/extractor/vimeo.py).
package vimeo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "vimeo" }

func (e *Extractor) Domains() []string {
	return []string{"vimeo.com", "player.vimeo.com"}
}

var reVideoID = regexp.MustCompile(`(?:vimeo\.com/(?:video/|channels/[^/]+/|groups/[^/]+/videos/|manage/videos/)?|player\.vimeo\.com/video/)(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.String())
}

type playerConfig struct {
	Video struct {
		ID       int     `json:"id"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Owner    struct {
			Name string `json:"name"`
		} `json:"owner"`
		Thumbs map[string]string `json:"thumbs"`
	} `json:"video"`
	Request struct {
		Files struct {
			Progressive []struct {
				URL     string  `json:"url"`
				Width   int     `json:"width"`
				Height  int     `json:"height"`
				FPS     float64 `json:"fps"`
				Quality string  `json:"quality"`
				Mime    string  `json:"mime"`
			} `json:"progressive"`
			HLS struct {
				CDNs map[string]struct {
					URL string `json:"url"`
				} `json:"cdns"`
				DefaultCDN string `json:"default_cdn"`
			} `json:"hls"`
		} `json:"files"`
	} `json:"request"`
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео Vimeo из %s", u)
	}
	id := m[1]
	cfgURL := "https://player.vimeo.com/video/" + id + "/config"
	raw, err := opts.Client.GetContext(ctx, cfgURL, map[string]string{
		"Referer": "https://vimeo.com/",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка конфига Vimeo: %w", err)
	}
	return ParseConfig(raw, id)
}

// ParseConfig разбирает JSON ответа player.vimeo.com/video/<id>/config.
func ParseConfig(data []byte, fallbackID string) (*model.VideoInfo, error) {
	var cfg playerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON Vimeo: %w", err)
	}
	id := fallbackID
	if cfg.Video.ID > 0 {
		id = strconv.Itoa(cfg.Video.ID)
	}
	thumb := cfg.Video.Thumbs["1280"]
	if thumb == "" {
		thumb = cfg.Video.Thumbs["base"]
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      cfg.Video.Title,
		URL:        "https://vimeo.com/" + id,
		WebpageURL: "https://vimeo.com/" + id,
		Extractor:  "vimeo",
		Duration:   cfg.Video.Duration,
		Uploader:   cfg.Video.Owner.Name,
		Thumbnail:  thumb,
	}

	for _, p := range cfg.Request.Files.Progressive {
		if p.URL == "" {
			continue
		}
		ext := "mp4"
		if strings.Contains(p.Mime, "webm") {
			ext = "webm"
		}
		f := model.Format{
			ID:       "http-" + p.Quality,
			URL:      p.URL,
			Ext:      ext,
			MIMEType: p.Mime,
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Width:    p.Width,
			Height:   p.Height,
			FPS:      p.FPS,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + p.Height + 150,
			Label:    p.Quality + " progressive",
		}
		info.Formats = append(info.Formats, f)
	}

	if cdn, ok := cfg.Request.Files.HLS.CDNs[cfg.Request.Files.HLS.DefaultCDN]; ok && cdn.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls-" + cfg.Request.Files.HLS.DefaultCDN,
			URL:         cdn.URL,
			ManifestURL: cdn.URL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10500,
			Label:       "HLS (" + cfg.Request.Files.HLS.DefaultCDN + ")",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы Vimeo не найдены (возможно видео приватное)")
	}
	return info, nil
}
