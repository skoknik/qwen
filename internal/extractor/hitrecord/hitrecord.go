// Package hitrecord — экстрактор HITRECORD hitrecord.org (1-to-1 аналог yt_dlp/extractor/hitrecord.py).
package hitrecord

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

func (e *Extractor) Name() string { return "hitrecord" }

func (e *Extractor) Domains() []string {
	return []string{"hitrecord.org", "www.hitrecord.org"}
}

var reRecordID = regexp.MustCompile(`/records/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRecordID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hitrecord"
	if m := reRecordID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://hitrecord.org/api/web/records/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("HitRecord: %w", err)
	}
	return ParseRecordJSON(raw, id, u.String())
}

type hrRecord struct {
	Title       string  `json:"title"`
	Body        string  `json:"body"`
	Duration    float64 `json:"duration"`
	SourceURL   struct {
		MP4URL string `json:"mp4_url"`
	} `json:"source_url"`
	User struct {
		Username string `json:"username"`
	} `json:"user"`
}

// ParseRecordJSON разбирает JSON-метаданные записи HITRECORD.
func ParseRecordJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r hrRecord
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON HitRecord: %w", err)
	}
	if r.SourceURL.MP4URL == "" {
		return nil, fmt.Errorf("потоки HitRecord %s не найдены", id)
	}
	title := r.Title
	if title == "" {
		title = "HITRECORD " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Body,
		Uploader:    r.User.Username,
		Duration:    r.Duration / 1000.0,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hitrecord",
		Formats: []model.Format{{
			ID:       "hr-mp4",
			URL:      r.SourceURL.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
