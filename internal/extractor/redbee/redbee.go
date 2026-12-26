// Package redbee — экстрактор Red Bee Media redbeemedia.com (1-to-1 аналог yt_dlp/extractor/redbee.py).
package redbee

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

func (e *Extractor) Name() string { return "redbee" }

func (e *Extractor) Domains() []string {
	return []string{"redbeemedia.com", "exposure.api.redbee.live"}
}

var reRedBeeID = regexp.MustCompile(`/asset/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRedBeeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "redbee"
	if m := reRedBeeID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://exposure.api.redbee.live/v2/customer/default/businessunit/default/entitlement/%s/play", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RedBee: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type redBeePlay struct {
	Title   string `json:"title"`
	Formats []struct {
		Format   string `json:"format"`
		MediaLoc string `json:"mediaLocator"`
		Live     bool   `json:"live"`
	} `json:"formats"`
}

// ParsePlayJSON разбирает JSON-потоки Red Bee Exposure API.
func ParsePlayJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p redBeePlay
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON RedBee: %w", err)
	}
	var formats []model.Format
	isLive := false
	for i, f := range p.Formats {
		if f.MediaLoc == "" {
			continue
		}
		if f.Live {
			isLive = true
		}
		ext := "m3u8"
		proto := "m3u8_native"
		if f.Format == "DASH" {
			ext = "mpd"
			proto = "http_dash_segments"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("redbee-%d", i),
			URL:      f.MediaLoc,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки RedBee %s не найдены", id)
	}
	title := p.Title
	if title == "" {
		title = "RedBee " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     isLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "redbee",
		Formats:    formats,
	}, nil
}
