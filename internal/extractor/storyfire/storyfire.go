// Package storyfire — экстрактор StoryFire storyfire.com (1-to-1 аналог yt_dlp/extractor/storyfire.py).
package storyfire

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "storyfire" }

func (e *Extractor) Domains() []string {
	return []string{"storyfire.com", "www.storyfire.com"}
}

var reStoryFireID = regexp.MustCompile(`/video-details/([a-f0-9]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStoryFireID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "storyfire"
	if m := reStoryFireID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://storyfire.com/app/generic/video-detail/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("StoryFire: %w", err)
	}
	return ParseDetailJSON(raw, id, u.String())
}

type storyFireResp struct {
	Video struct {
		Title         string  `json:"title"`
		Description   string  `json:"description"`
		Username      string  `json:"username"`
		StoryImage    string  `json:"storyImage"`
		VimeoVideoURL string  `json:"vimeoVideoURL"`
		VideoDuration float64 `json:"videoDuration"`
	} `json:"video"`
}

// ParseDetailJSON разбирает JSON-детали видео StoryFire.
func ParseDetailJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r storyFireResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON StoryFire: %w", err)
	}
	src := strings.TrimSpace(r.Video.VimeoVideoURL)
	if src == "" {
		return nil, fmt.Errorf("поток StoryFire %s не найден", id)
	}
	ext, proto := "mp4", "https"
	if strings.Contains(src, ".m3u8") {
		ext, proto = "m3u8", "m3u8_native"
	}
	title := strings.TrimSpace(r.Video.Title)
	if title == "" {
		title = "StoryFire " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Video.Description,
		Uploader:    r.Video.Username,
		Thumbnail:   r.Video.StoryImage,
		Duration:    r.Video.VideoDuration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "storyfire",
		Formats: []model.Format{{
			ID:       "storyfire-" + ext,
			URL:      src,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
