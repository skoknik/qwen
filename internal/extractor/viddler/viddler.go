// Package viddler — экстрактор Viddler viddler.com (1-to-1 аналог yt_dlp/extractor/viddler.py).
package viddler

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

func (e *Extractor) Name() string { return "viddler" }

func (e *Extractor) Domains() []string {
	return []string{"viddler.com", "www.viddler.com"}
}

var reViddlerID = regexp.MustCompile(`/(?:v|embed|iframe)/([0-9a-f]{8})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reViddlerID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reViddlerID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Viddler из %s", u)
	}
	id := m[1]
	apiURL := "https://api.viddler.com/api/v2/viddler.videos.getPlaybackDetails.json?video_id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Viddler API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type viddlerResp struct {
	Video struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Author      string  `json:"author"`
		Length      float64 `json:"length"`
		Thumbnail   string  `json:"thumbnail_url"`
		Files       []struct {
			ProfileID string `json:"profile_id"`
			URL       string `json:"url"`
			Ext       string `json:"ext"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		} `json:"files"`
	} `json:"video"`
}

// ParseVideoJSON разбирает playback JSON Viddler.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp viddlerResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Viddler: %w", err)
	}
	v := resp.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Uploader:    v.Author,
		Duration:    v.Length,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "viddler",
	}
	for i, f := range v.Files {
		if f.URL == "" {
			continue
		}
		ext := f.Ext
		if ext == "" {
			ext = "mp4"
		}
		fid := f.ProfileID
		if fid == "" {
			fid = fmt.Sprintf("viddler-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      f.URL,
			Ext:      ext,
			Protocol: "https",
			Width:    f.Width,
			Height:   f.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + f.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Viddler %s не найдены", id)
	}
	return info, nil
}
