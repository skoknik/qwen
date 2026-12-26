// Package parler — экстрактор Parler parler.com (1-to-1 аналог yt_dlp/extractor/parler.py).
package parler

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

func (e *Extractor) Name() string { return "parler" }

func (e *Extractor) Domains() []string {
	return []string{"parler.com", "www.parler.com"}
}

var reParlerID = regexp.MustCompile(`/post/([a-zA-Z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reParlerID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reParlerID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Parler из %s", u)
	}
	id := m[1]
	apiURL := "https://api.parler.com/v1/posts/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Parler API: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type parlerPost struct {
	ID       string `json:"id"`
	Body     string `json:"body"`
	Author   struct {
		Username string `json:"username"`
		Name     string `json:"name"`
	} `json:"author"`
	VideoURL  string `json:"video_url"`
	Thumbnail string `json:"thumbnail_url"`
}

// ParsePostJSON разбирает JSON поста Parler.
func ParsePostJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p parlerPost
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Parler: %w", err)
	}
	if p.VideoURL == "" {
		return nil, fmt.Errorf("видео Parler %s не найдено", fallbackID)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	title := p.Body
	if title == "" {
		title = "Parler " + id
	}
	uploader := p.Author.Name
	if uploader == "" {
		uploader = p.Author.Username
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Body,
		Uploader:    uploader,
		UploaderID:  p.Author.Username,
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "parler",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      p.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
