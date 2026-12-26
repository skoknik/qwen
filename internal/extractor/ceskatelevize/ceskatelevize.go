// Package ceskatelevize — экстрактор Česká televize iVysílání ceskatelevize.cz (1-to-1 аналог yt_dlp/extractor/ceskatelevize.py).
package ceskatelevize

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

func (e *Extractor) Name() string { return "ceskatelevize" }

func (e *Extractor) Domains() []string {
	return []string{"ceskatelevize.cz", "www.ceskatelevize.cz", "ct24.ceskatelevize.cz"}
}

var reCTID = regexp.MustCompile(`/(?:porady|ivysilani)/[^/]+/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCTID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Česká televize из %s", u)
	}
	id := m[1]
	apiURL := "https://api.ceskatelevize.cz/video/v1/playlist-vod/v1/stream-data/media/external/" + id + "?canPlayDrm=false&streamType=hls"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CeskaTelevize API: %w", err)
	}
	return ParseStreamData(raw, id, u.String())
}

type ctStreamData struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Streams     []struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	} `json:"streams"`
}

// ParseStreamData разбирает JSON-потоки api.ceskatelevize.cz.
func ParseStreamData(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var s ctStreamData
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON CeskaTelevize: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       s.Title,
		Description: s.Description,
		Duration:    float64(s.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ceskatelevize",
	}
	for i, st := range s.Streams {
		if st.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(st.URL, ".m3u8") || strings.EqualFold(st.Type, "hls") {
			proto = "m3u8"
		} else if strings.Contains(st.URL, ".mpd") || strings.EqualFold(st.Type, "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("ct-%d", i),
			URL:      st.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CeskaTelevize %s не найдены", id)
	}
	return info, nil
}
