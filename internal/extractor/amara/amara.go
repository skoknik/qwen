// Package amara — экстрактор Amara amara.org (1-to-1 аналог yt_dlp/extractor/amara.py).
package amara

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

func (e *Extractor) Name() string { return "amara" }

func (e *Extractor) Domains() []string {
	return []string{"amara.org", "www.amara.org"}
}

var reAmaraID = regexp.MustCompile(`/videos/([A-Za-z0-9]+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAmaraID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAmaraID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Amara из %s", u)
	}
	id := m[1]
	apiURL := "https://amara.org/api/videos/" + id + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Amara API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type amaraResp struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Duration    float64  `json:"duration"`
	Thumbnail   string   `json:"thumbnail"`
	AllURLs     []string `json:"all_urls"`
	Languages   []struct {
		Code        string `json:"code"`
		SubtitlesURI string `json:"subtitles_uri"`
	} `json:"languages"`
}

// ParseVideoJSON разбирает JSON видео и субтитров Amara API.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp amaraResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Amara: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if len(resp.AllURLs) == 0 {
		return nil, fmt.Errorf("исходный URL Amara %s не найден", id)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "Amara",
		URL:         resp.AllURLs[0],
		WebpageURL:  pageURL,
		Extractor:   "amara",
		Formats: []model.Format{{
			ID:       "source",
			URL:      resp.AllURLs[0],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}
	for _, lang := range resp.Languages {
		if lang.SubtitlesURI != "" {
			info.Subtitles = append(info.Subtitles, model.Subtitle{
				Lang: lang.Code,
				URL:  "https://amara.org" + lang.SubtitlesURI + "?format=vtt",
				Ext:  "vtt",
			})
		}
	}
	return info, nil
}
