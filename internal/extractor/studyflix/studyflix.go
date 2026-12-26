// Package studyflix — экстрактор Studyflix studyflix.de (1-to-1 аналог yt_dlp/extractor/studyflix.py).
package studyflix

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

func (e *Extractor) Name() string { return "studyflix" }

func (e *Extractor) Domains() []string {
	return []string{"studyflix.de", "www.studyflix.de"}
}

var reStudyflixID = regexp.MustCompile(`/[^/]+/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStudyflixID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "studyflix"
	if m := reStudyflixID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://studyflix.de/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Studyflix API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type studyflixVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON учебного ролика Studyflix.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v studyflixVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Studyflix: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток Studyflix %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "studyflix",
		Formats: []model.Format{{
			ID:       "studyflix-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
