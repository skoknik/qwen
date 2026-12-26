// Package trtworld — экстрактор TRT World trtworld.com (1-to-1 аналог yt_dlp/extractor/trtworld.py).
package trtworld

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

func (e *Extractor) Name() string { return "trtworld" }

func (e *Extractor) Domains() []string {
	return []string{"trtworld.com", "www.trtworld.com"}
}

var reTRTWorldID = regexp.MustCompile(`/video/[^/]+/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTRTWorldID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "trtworld"
	if m := reTRTWorldID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.trtworld.com/api/content/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TRTWorld API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type trtWorldResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"mainImageUrl"`
	VideoURL    string  `json:"videoUrl"`
}

// ParseVideoJSON разбирает JSON видео TRT World.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r trtWorldResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON TRTWorld: %w", err)
	}
	if r.VideoURL == "" {
		return nil, fmt.Errorf("поток TRTWorld %s не найден", id)
	}
	if r.ID != "" {
		id = r.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "trtworld",
		Formats: []model.Format{{
			ID:       "trtworld-hls",
			URL:      r.VideoURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
