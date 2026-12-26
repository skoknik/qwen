// Package thechosen — экстрактор The Chosen watch.thechosen.tv (1-to-1 аналог yt_dlp/extractor/thechosen.py).
package thechosen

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

func (e *Extractor) Name() string { return "thechosen" }

func (e *Extractor) Domains() []string {
	return []string{"watch.thechosen.tv", "thechosen.tv"}
}

var reChosenID = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reChosenID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "thechosen"
	if m := reChosenID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://watch.thechosen.tv/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TheChosen: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type chosenVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseVideoJSON разбирает JSON-метаданные эпизода The Chosen.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v chosenVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TheChosen: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "chosen-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "chosen-dash",
			URL:      v.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TheChosen %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "The Chosen " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "thechosen",
		Formats:     formats,
	}, nil
}
