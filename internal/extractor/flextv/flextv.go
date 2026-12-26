// Package flextv — экстрактор FlexTV flextv.co.kr (1-to-1 аналог yt_dlp/extractor/flextv.py).
package flextv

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

func (e *Extractor) Name() string { return "flextv" }

func (e *Extractor) Domains() []string {
	return []string{"flextv.co.kr", "www.flextv.co.kr"}
}

var reChannelID = regexp.MustCompile(`/channels/(\d+)/live`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reChannelID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "flextv"
	if m := reChannelID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.flextv.co.kr/api/channels/%s/stream?option=all", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FlexTV: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type flexStream struct {
	Title     string `json:"title"`
	Owner     string `json:"owner"`
	Thumbnail string `json:"thumbnail"`
	Sources   []struct {
		URL string `json:"url"`
	} `json:"sources"`
}

// ParseStreamJSON разбирает JSON-потоки live-канала FlexTV.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s flexStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON FlexTV: %w", err)
	}
	var formats []model.Format
	for i, src := range s.Sources {
		if src.URL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("flex-%d", i+1),
			URL:      src.URL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки FlexTV %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "FlexTV " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Owner,
		Thumbnail:  s.Thumbnail,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "flextv",
		Formats:    formats,
	}, nil
}
