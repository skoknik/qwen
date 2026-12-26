// Package wistia — экстрактор Wistia (1-to-1 аналог yt_dlp/extractor/wistia.py).
package wistia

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

func (e *Extractor) Name() string { return "wistia" }

func (e *Extractor) Domains() []string {
	return []string{"wistia.com", "wi.st", "fast.wistia.net", "fast.wistia.com"}
}

var reMediaID = regexp.MustCompile(`/(?:medias|embed/iframe|embed/medias)/([a-z0-9]{10})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMediaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Wistia из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, "https://fast.wistia.com/embed/medias/"+id+".json", map[string]string{
		"Referer": u.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("Wistia embed JSON: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type wistiaResp struct {
	Media struct {
		HashedID string  `json:"hashedId"`
		Name     string  `json:"name"`
		Duration float64 `json:"duration"`
		Assets   []struct {
			Type        string `json:"type"`
			Slug        string `json:"slug"`
			URL         string `json:"url"`
			Width       int    `json:"width"`
			Height      int    `json:"height"`
			Bitrate     int64  `json:"bitrate"`
			Size        int64  `json:"size"`
			Ext         string `json:"ext"`
			DisplayName string `json:"display_name"`
		} `json:"assets"`
	} `json:"media"`
}

// ParseMediaJSON разбирает JSON fast.wistia.com/embed/medias/{id}.json.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var wr wistiaResp
	if err := json.Unmarshal(data, &wr); err != nil {
		return nil, fmt.Errorf("разбор JSON Wistia: %w", err)
	}
	id := wr.Media.HashedID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      wr.Media.Name,
		Duration:   wr.Media.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "wistia",
	}
	for _, a := range wr.Media.Assets {
		if a.URL == "" {
			continue
		}
		if a.Type == "still_image" {
			if info.Thumbnail == "" {
				info.Thumbnail = a.URL
			}
			continue
		}
		if !strings.Contains(a.Type, "video") && !strings.Contains(a.Type, "hls") && a.Type != "original" {
			continue
		}
		ext := a.Ext
		if ext == "" {
			ext = "mp4"
		}
		proto := "https"
		if strings.Contains(a.Type, "hls") || strings.HasSuffix(a.URL, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       a.Slug,
			URL:      a.URL,
			Ext:      ext,
			Protocol: proto,
			Width:    a.Width,
			Height:   a.Height,
			TBR:      float64(a.Bitrate),
			Filesize: a.Size,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + a.Height,
			Label:    a.DisplayName,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы Wistia %s не найдены", id)
	}
	return info, nil
}
