// Package dailymail — экстрактор Daily Mail dailymail.co.uk (1-to-1 аналог yt_dlp/extractor/dailymail.py).
package dailymail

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

func (e *Extractor) Name() string { return "dailymail" }

func (e *Extractor) Domains() []string {
	return []string{"dailymail.co.uk", "www.dailymail.co.uk", "dailym.ai"}
}

var reDailyMailID = regexp.MustCompile(`/video/[^/]+/video-(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDailyMailID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDailyMailID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Daily Mail из %s", u)
	}
	id := m[1]
	apiURL := "https://www.dailymail.co.uk/api/player/" + id + "/video-sources.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Daily Mail API: %w", err)
	}
	return ParseSourcesJSON(raw, id, u.String())
}

type dmResp struct {
	Title    string  `json:"title"`
	Poster   string  `json:"poster"`
	Duration float64 `json:"duration"`
	Renditions []struct {
		URL              string `json:"url"`
		EncodingRate     int    `json:"encodingRate"`
		FrameWidth       int    `json:"frameWidth"`
		FrameHeight      int    `json:"frameHeight"`
		VideoContainer   string `json:"videoContainer"`
	} `json:"renditions"`
}

// ParseSourcesJSON разбирает JSON видео-источников Daily Mail.
func ParseSourcesJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp dmResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Daily Mail: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Thumbnail:  resp.Poster,
		Uploader:   "Daily Mail",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "dailymail",
	}
	for i, r := range resp.Renditions {
		if r.URL == "" {
			continue
		}
		proto := "https"
		if r.VideoContainer == "M2TS" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("dm-%d", i),
			URL:      r.URL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    r.FrameWidth,
			Height:   r.FrameHeight,
			Bitrate:  r.EncodingRate / 1000,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + r.FrameHeight,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Daily Mail %s не найдены", id)
	}
	return info, nil
}
