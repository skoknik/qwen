// Package yfanefa — экстрактор Yorkshire & North East Film Archive yfanefa.com (1-to-1 аналог yt_dlp/extractor/yfanefa.py).
package yfanefa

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

func (e *Extractor) Name() string { return "yfanefa" }

func (e *Extractor) Domains() []string {
	return []string{"yfanefa.com", "www.yfanefa.com"}
}

var reYFANEFAID = regexp.MustCompile(`/record/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYFANEFAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "yfanefa"
	if m := reYFANEFAID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.yfanefa.com/api/record/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("YFANEFA: %w", err)
	}
	return ParseRecordJSON(raw, id, u.String())
}

type yfanefaRecord struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	VideoURL    string  `json:"video_url"`
	HLSURL      string  `json:"hls_url"`
}

// ParseRecordJSON разбирает JSON-запись архива YFANEFA.
func ParseRecordJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r yfanefaRecord
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON YFANEFA: %w", err)
	}
	var formats []model.Format
	if r.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "yfanefa-hls",
			URL:      r.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if r.VideoURL != "" {
		formats = append(formats, model.Format{
			ID:       "yfanefa-mp4",
			URL:      r.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("видеозапись YFANEFA %s не найдена", id)
	}
	title := r.Title
	if title == "" {
		title = "YFANEFA " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "yfanefa",
		Formats:     formats,
	}, nil
}
