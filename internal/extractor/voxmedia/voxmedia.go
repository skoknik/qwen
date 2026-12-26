// Package voxmedia — экстрактор Vox Media (Vox, The Verge, Polygon, Eater, SB Nation) (1-to-1 аналог yt_dlp/extractor/voxmedia.py).
package voxmedia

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

func (e *Extractor) Name() string { return "voxmedia" }

func (e *Extractor) Domains() []string {
	return []string{"vox.com", "www.vox.com", "theverge.com", "www.theverge.com", "polygon.com", "www.polygon.com", "eater.com", "sbnation.com"}
}

var (
	reVoxPath   = regexp.MustCompile(`^/[^/]+/[^/]+`)
	reVoxVolume = regexp.MustCompile(`"volume_uuid"\s*:\s*"([0-9a-f-]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVoxPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Vox Media HTML: %w", err)
	}
	m := reVoxVolume.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("volume_uuid Vox Media не найден на %s", u)
	}
	apiURL := "https://volume.vox-cdn.com/api/v1/videos/" + string(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Vox Volume API: %w", err)
	}
	return ParseVolumeJSON(raw, string(m[1]), u.String())
}

type voxVolume struct {
	UUID        string  `json:"uuid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	PosterURL   string  `json:"poster_url"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVolumeJSON разбирает JSON Volume API Vox Media.
func ParseVolumeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v voxVolume
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Vox Media: %w", err)
	}
	id := v.UUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.PosterURL,
		Uploader:    "Vox Media",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "voxmedia",
	}
	if v.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.HLSURL, ManifestURL: v.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if v.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: v.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Vox Media %s не найдены", id)
	}
	return info, nil
}
