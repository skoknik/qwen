// Package wppilot — экстрактор WP Pilot pilot.wp.pl (1-to-1 аналог yt_dlp/extractor/wppilot.py).
package wppilot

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

func (e *Extractor) Name() string { return "wppilot" }

func (e *Extractor) Domains() []string {
	return []string{"pilot.wp.pl"}
}

var reWPPilotID = regexp.MustCompile(`/tv/#([^/?#]+)|/api/v1/channel/(\d+)|/tv/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWPPilotID.MatchString(u.Path) || (u.Path == "/tv/" && u.Fragment != "")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Fragment
	if id == "" {
		id = "wppilot"
		if m := reWPPilotID.FindStringSubmatch(u.Path); m != nil {
			for _, g := range m[1:] {
				if g != "" {
					id = g
					break
				}
			}
		}
	}
	apiURL := fmt.Sprintf("https://pilot.wp.pl/api/v1/channel/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WP Pilot: %w", err)
	}
	return ParseChannelJSON(raw, id, u.String())
}

type wpPilotResponse struct {
	Data struct {
		Name       string `json:"name"`
		StreamURLs []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"stream_channel"`
	} `json:"data"`
}

// ParseChannelJSON разбирает JSON-потоки канала WP Pilot.
func ParseChannelJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r wpPilotResponse
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON WP Pilot: %w", err)
	}
	var formats []model.Format
	for i, s := range r.Data.StreamURLs {
		if s.URL == "" {
			continue
		}
		ext := "m3u8"
		proto := "m3u8_native"
		if s.Type == "dash" {
			ext = "mpd"
			proto = "http_dash_segments"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("wppilot-%d", i),
			URL:      s.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки WP Pilot %s не найдены", id)
	}
	title := r.Data.Name
	if title == "" {
		title = "WP Pilot " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "wppilot",
		Formats:    formats,
	}, nil
}
