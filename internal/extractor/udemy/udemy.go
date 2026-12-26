// Package udemy — экстрактор Udemy udemy.com (1-to-1 аналог yt_dlp/extractor/udemy.py).
package udemy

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

func (e *Extractor) Name() string { return "udemy" }

func (e *Extractor) Domains() []string {
	return []string{"udemy.com", "www.udemy.com"}
}

var reUdemyLecture = regexp.MustCompile(`/course/([^/]+)/learn/lecture/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUdemyLecture.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reUdemyLecture.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID лекции Udemy из %s", u)
	}
	courseSlug, lectureID := m[1], m[2]
	apiURL := "https://www.udemy.com/api-2.0/users/me/subscribed-courses/" + url.PathEscape(courseSlug) + "/lectures/" + lectureID + "?fields[lecture]=asset,title,description"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Udemy lecture API: %w", err)
	}
	return ParseLectureJSON(raw, lectureID, u.String())
}

type udemyLecture struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Asset       struct {
		TimeEstimation int `json:"time_estimation"`
		StreamURLs     struct {
			Video []struct {
				File  string `json:"file"`
				Label string `json:"label"`
				Type  string `json:"type"`
			} `json:"Video"`
		} `json:"stream_urls"`
	} `json:"asset"`
}

// ParseLectureJSON разбирает JSON-лекцию Udemy API 2.0.
func ParseLectureJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var lec udemyLecture
	if err := json.Unmarshal(data, &lec); err != nil {
		return nil, fmt.Errorf("разбор JSON Udemy: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       lec.Title,
		Description: lec.Description,
		Duration:    float64(lec.Asset.TimeEstimation),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "udemy",
	}
	for i, s := range lec.Asset.StreamURLs.Video {
		if s.File == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.File, ".m3u8") || strings.Contains(s.Type, "mpegurl") {
			proto = "m3u8"
		}
		height := 0
		fmt.Sscanf(s.Label, "%d", &height)
		fid := s.Label
		if fid == "" {
			fid = fmt.Sprintf("udemy-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.File,
			Ext:      "mp4",
			Protocol: proto,
			Height:   height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Udemy %s не найдены", id)
	}
	return info, nil
}
