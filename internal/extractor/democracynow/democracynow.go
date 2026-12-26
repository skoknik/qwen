// Package democracynow — экстрактор Democracy Now! (1-to-1 аналог yt_dlp/extractor/democracynow.py).
package democracynow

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

func (e *Extractor) Name() string { return "democracynow" }

func (e *Extractor) Domains() []string {
	return []string{"democracynow.org", "www.democracynow.org"}
}

var reDNPath = regexp.MustCompile(`/(?:shows/)?\d{4}/\d{1,2}/\d{1,2}/[^?#]+`)
var reDNJSON = regexp.MustCompile(`<script[^>]+type=["']text/json["'][^>]*>(\{.*?\})</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDNPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Democracy Now: %w", err)
	}
	m := reDNJSON.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("JSON метаданных Democracy Now не найден на %s", u)
	}
	return ParseMediaJSON(m[1], u.Path, u.String())
}

type dnResp struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	File        string `json:"file"`
	Audio       string `json:"audio"`
	Image       string `json:"image"`
}

// ParseMediaJSON разбирает встроенный JSON Democracy Now!.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp dnResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Democracy Now: %w", err)
	}
	info := &model.VideoInfo{
		ID:          fallbackID,
		Title:       resp.Title,
		Description: resp.Description,
		Thumbnail:   resp.Image,
		Uploader:    "Democracy Now!",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "democracynow",
	}
	if resp.File != "" {
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(resp.File) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "video",
			URL:      resp.File,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.Audio != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "audio",
			URL:      resp.Audio,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Democracy Now %s не найдены", fallbackID)
	}
	return info, nil
}
