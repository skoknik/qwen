// Package tf1 — экстрактор TF1+ / MYTF1 tf1.fr (1-to-1 аналог yt_dlp/extractor/tf1.py).
package tf1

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

func (e *Extractor) Name() string { return "tf1" }

func (e *Extractor) Domains() []string {
	return []string{"tf1.fr", "www.tf1.fr", "mytf1.fr", "wat.tv"}
}

var reTF1ID = regexp.MustCompile(`(?:videos/|wat\.tv/video/|stream/)([a-zA-Z0-9_-]+)-(\d+)(?:\.html)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTF1ID.MatchString(u.Path) || strings.Contains(u.Path, "/videos/")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reTF1ID.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID видео TF1 из %s", u)
	}
	apiURL := "https://mediainfo.tf1.fr/mediainfocombo/" + id + "?context=MYTF1&pver=4001000"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TF1 mediainfo: %w", err)
	}
	return ParseMediaInfo(raw, id, u.String())
}

type tf1MediaInfo struct {
	Delivery struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	} `json:"delivery"`
	Media struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Poster      string `json:"poster"`
		Program     string `json:"program"`
	} `json:"media"`
}

// ParseMediaInfo разбирает JSON mediainfo.tf1.fr.
func ParseMediaInfo(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var m tf1MediaInfo
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON TF1: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Media.Title,
		Description: m.Media.Description,
		Duration:    float64(m.Media.Duration),
		Thumbnail:   m.Media.Poster,
		Series:      m.Media.Program,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tf1",
	}
	if m.Delivery.URL != "" {
		proto := "https"
		ext := "mp4"
		if strings.Contains(m.Delivery.URL, ".m3u8") || strings.EqualFold(m.Delivery.Format, "hls") {
			proto = "m3u8"
		} else if strings.Contains(m.Delivery.URL, ".mpd") || strings.EqualFold(m.Delivery.Format, "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "tf1-" + proto,
			URL:      m.Delivery.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TF1 %s не найдены", id)
	}
	return info, nil
}
