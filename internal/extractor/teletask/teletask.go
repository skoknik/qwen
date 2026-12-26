// Package teletask — экстрактор tele-TASK HPI tele-task.de (1-to-1 аналог yt_dlp/extractor/teletask.py).
package teletask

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

func (e *Extractor) Name() string { return "teletask" }

func (e *Extractor) Domains() []string {
	return []string{"tele-task.de", "www.tele-task.de"}
}

var reLectureID = regexp.MustCompile(`/lecture/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLectureID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "teletask"
	if m := reLectureID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.tele-task.de/api/lecture/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TeleTask: %w", err)
	}
	return ParseLectureJSON(raw, id, u.String())
}

type ttLecture struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Speaker     string  `json:"speaker"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	DesktopMP4  string  `json:"desktop_mp4"`
	SpeakerMP4  string  `json:"speaker_mp4"`
}

// ParseLectureJSON разбирает JSON-метаданные лекции HPI tele-TASK.
func ParseLectureJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var l ttLecture
	if err := json.Unmarshal([]byte(raw), &l); err != nil {
		return nil, fmt.Errorf("разбор JSON TeleTask: %w", err)
	}
	var formats []model.Format
	if l.DesktopMP4 != "" {
		formats = append(formats, model.Format{
			ID:       "tt-desktop",
			URL:      l.DesktopMP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if l.SpeakerMP4 != "" {
		formats = append(formats, model.Format{
			ID:       "tt-speaker",
			URL:      l.SpeakerMP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TeleTask %s не найдены", id)
	}
	title := l.Title
	if title == "" {
		title = "tele-TASK " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: l.Description,
		Uploader:    l.Speaker,
		Duration:    l.Duration,
		Thumbnail:   l.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "teletask",
		Formats:     formats,
	}, nil
}
