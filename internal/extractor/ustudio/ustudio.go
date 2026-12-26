// Package ustudio — экстрактор uStudio ustudio.com (1-to-1 аналог yt_dlp/extractor/ustudio.py).
package ustudio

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

func (e *Extractor) Name() string { return "ustudio" }

func (e *Extractor) Domains() []string {
	return []string{"ustudio.com", "embed.ustudio.com", "app.ustudio.com"}
}

var reUStudioID = regexp.MustCompile(`/embed/([a-zA-Z0-9]+)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUStudioID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	destID, videoID := "dest", "ustudio"
	if m := reUStudioID.FindStringSubmatch(u.Path); m != nil {
		destID, videoID = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://embed.ustudio.com/embed/%s/%s/config.json", url.PathEscape(destID), url.PathEscape(videoID))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("uStudio: %w", err)
	}
	return ParseConfigJSON(raw, videoID, u.String())
}

type uStudioConfig struct {
	Videos []struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Transcodes  []struct {
			URL    string `json:"url"`
			Format string `json:"format"`
			Height int    `json:"height"`
		} `json:"transcodes"`
	} `json:"videos"`
}

// ParseConfigJSON разбирает JSON-конфигурацию uStudio.
func ParseConfigJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c uStudioConfig
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON uStudio: %w", err)
	}
	if len(c.Videos) == 0 {
		return nil, fmt.Errorf("видео uStudio %s не найдено", id)
	}
	v := c.Videos[0]
	var formats []model.Format
	for i, tr := range v.Transcodes {
		if tr.URL == "" {
			continue
		}
		ext := tr.Format
		if ext == "" {
			ext = "mp4"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("ustudio-%d", i),
			URL:      tr.URL,
			Ext:      ext,
			Protocol: "https",
			Height:   tr.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + tr.Height,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки uStudio %s не найдены", id)
	}
	title := v.Name
	if title == "" {
		title = "uStudio " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ustudio",
		Formats:     formats,
	}, nil
}
