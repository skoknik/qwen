// Package thestar — экстрактор Toronto Star (Канада) thestar.com (1-to-1 аналог yt_dlp/extractor/thestar.py).
package thestar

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

func (e *Extractor) Name() string { return "thestar" }

func (e *Extractor) Domains() []string {
	return []string{"thestar.com", "www.thestar.com"}
}

var (
	reStarPath    = regexp.MustCompile(`^/[^/]+/[^/]+`)
	reStarVideoID = regexp.MustCompile(`data-video-id="(\d+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStarPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Toronto Star HTML: %w", err)
	}
	m := reStarVideoID.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("video ID Toronto Star не найден на %s", u)
	}
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/794267642001/videos/" + string(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Toronto Star Playback API: %w", err)
	}
	return ParsePlaybackJSON(raw, string(m[1]), u.String())
}

type starPlayback struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParsePlaybackJSON разбирает JSON видео Toronto Star.
func ParsePlaybackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p starPlayback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Toronto Star: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Name,
		Description: p.Description,
		Duration:    p.DurationMS / 1000.0,
		Thumbnail:   p.Poster,
		Uploader:    "Toronto Star",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "thestar",
	}
	for i, s := range p.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		manifest := ""
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
			manifest = s.Src
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("src-%d", i), URL: s.Src, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Toronto Star %s не найдены", id)
	}
	return info, nil
}
