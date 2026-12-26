// Package gamedevtv — экстрактор GameDev.tv gamedev.tv (1-to-1 аналог yt_dlp/extractor/gamedevtv.py).
package gamedevtv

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

func (e *Extractor) Name() string { return "gamedevtv" }

func (e *Extractor) Domains() []string {
	return []string{"gamedev.tv", "www.gamedev.tv"}
}

var reGameDevPath = regexp.MustCompile(`/courses/enrolled/\d+/lectures/(\d+)|/courses/[^/]+/lectures/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGameDevPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "gamedevtv"
	if m := reGameDevPath.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://www.gamedev.tv/api/v1/lectures/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GameDev.tv API: %w", err)
	}
	return ParseLectureJSON(raw, id, u.String())
}

type gameDevLecture struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseLectureJSON разбирает JSON лекции GameDev.tv.
func ParseLectureJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var lec gameDevLecture
	if err := json.Unmarshal(data, &lec); err != nil {
		return nil, fmt.Errorf("разбор JSON GameDev.tv: %w", err)
	}
	if lec.StreamURL == "" {
		return nil, fmt.Errorf("поток GameDev.tv %s не найден", id)
	}
	if lec.ID != "" {
		id = lec.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       lec.Title,
		Description: lec.Description,
		Duration:    lec.Duration,
		Thumbnail:   lec.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gamedevtv",
		Formats: []model.Format{{
			ID:       "gamedevtv-hls",
			URL:      lec.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
