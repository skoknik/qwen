// Package vgtv — экстрактор VGTV (Норвегия) vgtv.no (1-to-1 аналог yt_dlp/extractor/vgtv.py).
package vgtv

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

func (e *Extractor) Name() string { return "vgtv" }

func (e *Extractor) Domains() []string {
	return []string{"vgtv.no", "www.vgtv.no", "tv.aftonbladet.se", "bt.no", "ap.no"}
}

var reVGTVID = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVGTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVGTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID VGTV из %s", u)
	}
	apiURL := "https://svp.vg.no/svp/api/v1/vgtv/assets/" + m[1] + "?appName=vgtv-website"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("VGTV SVP API: %w", err)
	}
	return ParseAssetJSON(raw, m[1], u.String())
}

type vgtvAsset struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Images      struct {
		Main string `json:"main"`
	} `json:"images"`
	StreamURLs struct {
		HLS string `json:"hls"`
		MP4 string `json:"mp4"`
	} `json:"streamUrls"`
}

// ParseAssetJSON разбирает JSON SVP API (svp.vg.no) для VGTV.
func ParseAssetJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a vgtvAsset
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON VGTV: %w", err)
	}
	id := fallbackID
	if a.ID > 0 {
		id = fmt.Sprintf("%d", a.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.DurationMS / 1000.0,
		Thumbnail:   a.Images.Main,
		Uploader:    "VGTV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vgtv",
	}
	if a.StreamURLs.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: a.StreamURLs.HLS, ManifestURL: a.StreamURLs.HLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if a.StreamURLs.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: a.StreamURLs.MP4,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VGTV %s не найдены", id)
	}
	return info, nil
}
