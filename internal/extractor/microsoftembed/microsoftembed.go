// Package microsoftembed — экстрактор Microsoft Embed / Microsoft Learn (1-to-1 аналог yt_dlp/extractor/microsoftembed.py).
package microsoftembed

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

func (e *Extractor) Name() string { return "microsoftembed" }

func (e *Extractor) Domains() []string {
	return []string{"learn.microsoft.com", "microsoft.com", "www.microsoft.com"}
}

var reMSEmbedID = regexp.MustCompile(`/videoplayer/embed/([a-zA-Z0-9_-]+)|/shows/[^/?#]+/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMSEmbedID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "microsoftembed"
	if m := reMSEmbedID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://learn.microsoft.com/api/video/public/v1/entries/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MicrosoftEmbed: %w", err)
	}
	return ParseEntryJSON(raw, id, u.String())
}

type msEntry struct {
	Entry struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"durationInSeconds"`
		HLSURL      string  `json:"publicVideo"`
		MP4URL      string  `json:"highQualityVideoUrl"`
	} `json:"entry"`
}

// ParseEntryJSON разбирает JSON-ответ Microsoft Learn Video API.
func ParseEntryJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var e msEntry
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return nil, fmt.Errorf("разбор JSON MicrosoftEmbed: %w", err)
	}
	var formats []model.Format
	if e.Entry.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "ms-hls",
			URL:      e.Entry.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if e.Entry.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "ms-mp4",
			URL:      e.Entry.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MicrosoftEmbed %s не найдены", id)
	}
	title := e.Entry.Title
	if title == "" {
		title = "Microsoft Video " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: e.Entry.Description,
		Duration:    e.Entry.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "microsoftembed",
		Formats:     formats,
	}, nil
}
