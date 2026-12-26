// Package npr — экстрактор NPR npr.org (1-to-1 аналог yt_dlp/extractor/npr.py).
package npr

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

func (e *Extractor) Name() string { return "npr" }

func (e *Extractor) Domains() []string {
	return []string{"npr.org", "www.npr.org"}
}

var reNPRStoryID = regexp.MustCompile(`/\d{4}/\d{2}/\d{2}/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNPRStoryID.MatchString(u.Path) || strings.HasPrefix(u.Path, "/sections/")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "npr"
	if m := reNPRStoryID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NPR webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reNPRAudioAttr = regexp.MustCompile(`data-play-all=['"](\{.*?\})['"]`)

type nprAudioData struct {
	AudioData []struct {
		UID       string `json:"uid"`
		Title     string `json:"title"`
		Duration  int    `json:"duration"`
		AudioURL  string `json:"audioUrl"`
		StoryTitle string `json:"storyTitle"`
	} `json:"audioData"`
}

// ParseWebpage извлекает аудиопоток NPR из атрибута data-play-all или HTML-метаданных.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "npr",
	}
	if m := reNPRAudioAttr.FindStringSubmatch(htmlDoc); m != nil {
		raw := strings.ReplaceAll(m[1], "&quot;", `"`)
		var d nprAudioData
		if err := json.Unmarshal([]byte(raw), &d); err == nil {
			for i, a := range d.AudioData {
				if a.AudioURL == "" {
					continue
				}
				if info.Title == "" && a.Title != "" {
					info.Title = a.Title
				}
				if info.Duration == 0 && a.Duration > 0 {
					info.Duration = a.Duration
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("npr-audio-%d", i),
					URL:      a.AudioURL,
					Ext:      "mp3",
					Protocol: "https",
					HasVideo: false,
					HasAudio: true,
					Quality:  128,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки NPR %s не найдены", id)
	}
	return info, nil
}
