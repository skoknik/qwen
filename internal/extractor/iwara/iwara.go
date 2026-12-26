// Package iwara — экстрактор Iwara iwara.tv (1-to-1 аналог yt_dlp/extractor/iwara.py).
package iwara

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

func (e *Extractor) Name() string { return "iwara" }

func (e *Extractor) Domains() []string {
	return []string{"iwara.tv", "www.iwara.tv", "ecchi.iwara.tv", "api.iwara.tv"}
}

var reIwaraID = regexp.MustCompile(`/(?:video|videos)/([A-Za-z0-9_-]{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIwaraID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "iwara"
	if m := reIwaraID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.iwara.tv/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Iwara: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type iwaraVideo struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Body     string  `json:"body"`
	FileURL  string  `json:"fileUrl"`
	Duration float64 `json:"duration"`
	User     struct {
		Name string `json:"name"`
	} `json:"user"`
	Files []struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Src  struct {
			View     string `json:"view"`
			Download string `json:"download"`
		} `json:"src"`
	} `json:"files"`
}

// ParseVideoJSON разбирает JSON-ответ API Iwara.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v iwaraVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Iwara: %w", err)
	}
	var formats []model.Format
	for i, f := range v.Files {
		src := f.Src.View
		if src == "" {
			src = f.Src.Download
		}
		if src == "" {
			continue
		}
		if strings.HasPrefix(src, "//") {
			src = "https:" + src
		}
		q := 10720 - i*100
		if strings.EqualFold(f.Name, "Source") {
			q = 11080
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("iwara-%s", strings.ToLower(f.Name)),
			URL:      src,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(formats) == 0 && v.FileURL != "" {
		formats = append(formats, model.Format{
			ID:       "iwara-source",
			URL:      v.FileURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Iwara %s не найдены", id)
	}
	title := strings.TrimSpace(v.Title)
	if title == "" {
		title = "Iwara " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Body,
		Uploader:    v.User.Name,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "iwara",
		Formats:     formats,
	}, nil
}
