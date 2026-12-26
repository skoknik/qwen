// Package tv2 — экстрактор TV 2 (Дания / Норвегия) tv2.no / tv2.dk (1-to-1 аналог yt_dlp/extractor/tv2.py).
package tv2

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

func (e *Extractor) Name() string { return "tv2" }

func (e *Extractor) Domains() []string {
	return []string{"tv2.no", "www.tv2.no", "tv2.dk", "play.tv2.no"}
}

var reTV2ID = regexp.MustCompile(`/(?:v|video|a)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV2ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTV2ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TV2 из %s", u)
	}
	id := m[1]
	apiURL := "https://sumo.tv2.no/api/web/asset/" + id + "/play.json?protocol=HLS"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TV2 API: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type tv2Play struct {
	Playback struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Items       []struct {
			URL      string `json:"url"`
			Protocol string `json:"mediaFormat"`
		} `json:"items"`
	} `json:"playback"`
}

// ParsePlayJSON разбирает JSON TV2 Play API.
func ParsePlayJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p tv2Play
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON TV2: %w", err)
	}
	pb := p.Playback
	info := &model.VideoInfo{
		ID:          id,
		Title:       pb.Title,
		Description: pb.Description,
		Duration:    float64(pb.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tv2",
	}
	for i, it := range pb.Items {
		if it.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(it.URL, ".m3u8") || strings.EqualFold(it.Protocol, "hls") {
			proto = "m3u8"
		} else if strings.Contains(it.URL, ".mpd") || strings.EqualFold(it.Protocol, "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tv2-%d", i),
			URL:      it.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TV2 %s не найдены", id)
	}
	return info, nil
}
