// Package canalalpha — экстрактор Canal Alpha canalalpha.ch (1-to-1 аналог yt_dlp/extractor/canalalpha.py).
package canalalpha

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

func (e *Extractor) Name() string { return "canalalpha" }

func (e *Extractor) Domains() []string {
	return []string{"canalalpha.ch", "www.canalalpha.ch"}
}

var reCanalAlphaPath = regexp.MustCompile(`/play/[a-z0-9-]+/[a-z0-9-]+/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCanalAlphaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "canalalpha"
	if m := reCanalAlphaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.canalalpha.ch/api/v1/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CanalAlpha: %w", err)
	}
	return ParseAPIResponse(raw, id, u.String())
}

type canalAlphaResp struct {
	Title       string  `json:"title"`
	Description string  `json:"shortDesc"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Video       struct {
		Manifests struct {
			HLS string `json:"hls"`
		} `json:"manifests"`
		MP4 []struct {
			URL     string `json:"url"`
			Quality string `json:"quality"`
		} `json:"mp4"`
	} `json:"video"`
}

// ParseAPIResponse разбирает JSON-ответ API Canal Alpha.
func ParseAPIResponse(raw, id, pageURL string) (*model.VideoInfo, error) {
	var resp canalAlphaResp
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CanalAlpha: %w", err)
	}
	var formats []model.Format
	if resp.Video.Manifests.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "hls",
			URL:      resp.Video.Manifests.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, m := range resp.Video.MP4 {
		if m.URL == "" {
			continue
		}
		fid := m.Quality
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		formats = append(formats, model.Format{
			ID:       fid,
			URL:      m.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки CanalAlpha %s не найдены", id)
	}
	title := resp.Title
	if title == "" {
		title = "Canal Alpha " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "canalalpha",
		Formats:     formats,
	}, nil
}
