// Package udn — экстрактор UDN Video video.udn.com (1-to-1 аналог yt_dlp/extractor/udn.py).
package udn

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

func (e *Extractor) Name() string { return "udn" }

func (e *Extractor) Domains() []string {
	return []string{"video.udn.com", "udn.com"}
}

var reUDNID = regexp.MustCompile(`/embed/news/(\d+)|/news/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUDNID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "udn"
	if m := reUDNID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://video.udn.com/api/news/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("UDN: %w", err)
	}
	return ParseNewsJSON(raw, id, u.String())
}

type udnNews struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Video       struct {
		M3U8 string `json:"m3u8"`
		MP4  string `json:"mp4"`
	} `json:"video"`
}

// ParseNewsJSON разбирает JSON-метаданные новостного видео UDN.
func ParseNewsJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var n udnNews
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		return nil, fmt.Errorf("разбор JSON UDN: %w", err)
	}
	var formats []model.Format
	if n.Video.M3U8 != "" {
		formats = append(formats, model.Format{
			ID:       "udn-hls",
			URL:      n.Video.M3U8,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if n.Video.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "udn-mp4",
			URL:      n.Video.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки UDN %s не найдены", id)
	}
	title := n.Title
	if title == "" {
		title = "UDN " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: n.Description,
		Duration:    n.Duration,
		Thumbnail:   n.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "udn",
		Formats:     formats,
	}, nil
}
