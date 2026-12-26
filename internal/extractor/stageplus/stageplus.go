// Package stageplus — экстрактор Deutsche Grammophon STAGE+ stage-plus.com (1-to-1 аналог yt_dlp/extractor/stageplus.py).
package stageplus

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

func (e *Extractor) Name() string { return "stageplus" }

func (e *Extractor) Domains() []string {
	return []string{"stage-plus.com", "www.stage-plus.com"}
}

var reStagePath = regexp.MustCompile(`/(?:video|audio)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStagePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "stageplus"
	if m := reStagePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.stage-plus.com/api/v1/stream/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("StagePlus: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type spStream struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
	DASHURL     string  `json:"dashUrl"`
}

// ParseStreamJSON разбирает JSON-метаданные концерта STAGE+.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v spStream
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON StagePlus: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "stageplus-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  12160,
		})
	}
	if v.DASHURL != "" {
		formats = append(formats, model.Format{
			ID:       "stageplus-dash",
			URL:      v.DASHURL,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  12160,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки StagePlus %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "STAGE+ " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "stageplus",
		Formats:     formats,
	}, nil
}
