// Package teamcoco — экстрактор Team Coco teamcoco.com (1-to-1 аналог yt_dlp/extractor/teamcoco.py).
package teamcoco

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

func (e *Extractor) Name() string { return "teamcoco" }

func (e *Extractor) Domains() []string {
	return []string{"teamcoco.com", "www.teamcoco.com"}
}

var reTeamCocoPath = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTeamCocoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "teamcoco"
	if m := reTeamCocoPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://teamcoco.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TeamCoco API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type teamCocoVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"teaser"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumb"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео Team Coco.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v teamCocoVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TeamCoco: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток TeamCoco %s не найден", id)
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
		Extractor:   "teamcoco",
		Formats: []model.Format{{
			ID:       "teamcoco-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
