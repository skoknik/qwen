// Package youku — экстрактор Youku v.youku.com (1-to-1 аналог yt_dlp/extractor/youku.py).
package youku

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

func (e *Extractor) Name() string { return "youku" }

func (e *Extractor) Domains() []string {
	return []string{"v.youku.com", "youku.com", "player.youku.com", "m.youku.com"}
}

var reYoukuID = regexp.MustCompile(`(?:id_|embed/)([A-Za-z0-9=]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYoukuID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYoukuID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Youku из %s", u)
	}
	id := m[1]
	apiURL := "https://ups.youku.com/ups/get.json?vid=" + url.QueryEscape(id) + "&ccode=0502&client_ip=192.168.1.1"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Youku UPS API: %w", err)
	}
	return ParseUPSJSON(raw, id, u.String())
}

type youkuUPS struct {
	Data struct {
		Video struct {
			Title    string  `json:"title"`
			Seconds  float64 `json:"seconds"`
			Logo     string  `json:"logo"`
			Username string  `json:"username"`
		} `json:"video"`
		Stream []struct {
			StreamType string `json:"stream_type"`
			M3U8URL    string `json:"m3u8_url"`
			Width      int    `json:"width"`
			Height     int    `json:"height"`
		} `json:"stream"`
	} `json:"data"`
}

// ParseUPSJSON разбирает JSON ups.youku.com/ups/get.json.
func ParseUPSJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var u youkuUPS
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, fmt.Errorf("разбор JSON Youku: %w", err)
	}
	v := u.Data.Video
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Uploader:   v.Username,
		Duration:   v.Seconds,
		Thumbnail:  v.Logo,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "youku",
	}
	for i, s := range u.Data.Stream {
		if s.M3U8URL == "" {
			continue
		}
		proto := "m3u8"
		if !strings.Contains(s.M3U8URL, ".m3u8") {
			proto = "https"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("youku-%s-%d", s.StreamType, i),
			URL:      s.M3U8URL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    s.Width,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Youku %s не найдены", id)
	}
	return info, nil
}
