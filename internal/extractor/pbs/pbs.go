// Package pbs — экстрактор PBS pbs.org / video.pbs.org (1-to-1 аналог yt_dlp/extractor/pbs.py).
package pbs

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

func (e *Extractor) Name() string { return "pbs" }

func (e *Extractor) Domains() []string {
	return []string{"pbs.org", "www.pbs.org", "video.pbs.org", "player.pbs.org"}
}

var rePBSID = regexp.MustCompile(`/(?:video|portalplayer|viralplayer)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePBSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePBSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID PBS из %s", u)
	}
	id := m[1]
	apiURL := "https://player.pbs.org/portalplayer/" + id + "/"
	htmlDoc, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PBS player: %w", err)
	}
	return ParsePlayerHTML(htmlDoc, id, u.String())
}

var rePBSVideoBridge = regexp.MustCompile(`window\.videoBridge\s*=\s*(\{.*?\});`)

type pbsBridge struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Program   string `json:"program"`
	Duration  int    `json:"duration"`
	ImageURL  string `json:"image_url"`
	Encodings []string `json:"encodings"`
}

// ParsePlayerHTML разбирает JSON window.videoBridge плеера PBS.
func ParsePlayerHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := rePBSVideoBridge.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("window.videoBridge PBS %s не найден", id)
	}
	var b pbsBridge
	if err := json.Unmarshal([]byte(m[1]), &b); err != nil {
		return nil, fmt.Errorf("разбор JSON PBS: %w", err)
	}
	if b.ID != "" {
		id = b.ID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      b.Title,
		Series:     b.Program,
		Duration:   float64(b.Duration),
		Thumbnail:  b.ImageURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pbs",
	}
	for i, enc := range b.Encodings {
		if enc == "" {
			continue
		}
		proto := "https"
		if strings.Contains(enc, ".m3u8") || strings.Contains(enc, "hls") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("pbs-%d", i),
			URL:      enc,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки PBS %s не найдены", id)
	}
	return info, nil
}
