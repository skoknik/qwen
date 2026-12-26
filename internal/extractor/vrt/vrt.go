// Package vrt — экстрактор VRT MAX / VRT NWS vrt.be (1-to-1 аналог yt_dlp/extractor/vrt.py).
package vrt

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

func (e *Extractor) Name() string { return "vrt" }

func (e *Extractor) Domains() []string {
	return []string{"vrt.be", "www.vrt.be"}
}

var reVRTPath = regexp.MustCompile(`/vrtmax/a-z/[^/]+/[^/]+/([^/?#]+)|/vrtnws/[^/]+/\d{4}/\d{2}/\d{2}/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVRTPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vrt"
	if m := reVRTPath.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://media-services-public.vrt.be/vualto-video-aggregator-web/rest/external/v2/videos/" + url.PathEscape(id) + "?client=vrtvideo"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("VRT API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type vrtVideo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	PosterURL   string `json:"posterImageUrl"`
	TargetURLs  []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"targetUrls"`
}

// ParseVideoJSON разбирает JSON media-services-public.vrt.be.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v vrtVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON VRT: %w", err)
	}
	dur := v.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    dur,
		Thumbnail:   v.PosterURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vrt",
	}
	for i, t := range v.TargetURLs {
		if t.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(strings.ToLower(t.Type), "hls") || strings.Contains(t.URL, ".m3u8") {
			proto = "m3u8"
		} else if strings.Contains(strings.ToLower(t.Type), "dash") || strings.Contains(t.URL, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("vrt-%s-%d", strings.ToLower(t.Type), i),
			URL:      t.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VRT %s не найдены", id)
	}
	return info, nil
}
