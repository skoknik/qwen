// Package urplay — экстрактор UR Play urplay.se (1-to-1 аналог yt_dlp/extractor/urplay.py).
package urplay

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

func (e *Extractor) Name() string { return "urplay" }

func (e *Extractor) Domains() []string {
	return []string{"urplay.se", "www.urplay.se", "urskola.se"}
}

var reURPlayID = regexp.MustCompile(`/program/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reURPlayID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "urplay"
	if m := reURPlayID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://urplay.se/api/v1/product/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("UR Play API: %w", err)
	}
	return ParseProductJSON(raw, id, u.String())
}

type urProduct struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	Streaming   struct {
		HD struct {
			Location string `json:"location"`
		} `json:"hd"`
		SD struct {
			Location string `json:"location"`
		} `json:"sd"`
	} `json:"streamingInfo"`
}

// ParseProductJSON разбирает JSON программы UR Play.
func ParseProductJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p urProduct
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON UR Play: %w", err)
	}
	if p.ID != "" {
		id = p.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "urplay",
	}
	if p.Streaming.HD.Location != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "urplay-hd",
			URL:      p.Streaming.HD.Location,
			Ext:      "mp4",
			Protocol: "m3u8",
			Height:   720,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if p.Streaming.SD.Location != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "urplay-sd",
			URL:      p.Streaming.SD.Location,
			Ext:      "mp4",
			Protocol: "m3u8",
			Height:   480,
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки UR Play %s не найдены", id)
	}
	return info, nil
}
