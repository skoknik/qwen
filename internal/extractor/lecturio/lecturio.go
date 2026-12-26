// Package lecturio — экстрактор Lecturio lecturio.com / lecturio.de (1-to-1 аналог yt_dlp/extractor/lecturio.py).
package lecturio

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

func (e *Extractor) Name() string { return "lecturio" }

func (e *Extractor) Domains() []string {
	return []string{"lecturio.com", "www.lecturio.com", "app.lecturio.com", "lecturio.de", "www.lecturio.de"}
}

var reLecturioPath = regexp.MustCompile(`/(?:lecture|course|video)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLecturioPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLecturioPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Lecturio из %s", u)
	}
	apiURL := "https://app.lecturio.com/api/en/latest/html5/lecture/" + m[1] + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Lecturio API: %w", err)
	}
	return ParseLectureJSON(raw, m[1], u.String())
}

type lecturioLecture struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	Content  struct {
		Media []struct {
			Label  string `json:"label"`
			File   string `json:"file"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"media"`
	} `json:"content"`
}

// ParseLectureJSON разбирает JSON лекции Lecturio API.
func ParseLectureJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var lec lecturioLecture
	if err := json.Unmarshal(data, &lec); err != nil {
		return nil, fmt.Errorf("разбор JSON Lecturio: %w", err)
	}
	id := lec.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      lec.Title,
		Duration:   lec.Duration,
		Thumbnail:  lec.Poster,
		Uploader:   "Lecturio",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "lecturio",
	}
	for i, m := range lec.Content.Media {
		if m.File == "" {
			continue
		}
		fid := m.Label
		if fid == "" {
			fid = fmt.Sprintf("media-%d", i)
		}
		q := m.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: m.File,
			Ext: "mp4", Protocol: "https", Width: m.Width, Height: m.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео Lecturio %s не найдено", id)
	}
	return info, nil
}
