// Package mediasite — экстрактор Sonic Foundry Mediasite mediasite.com (1-to-1 аналог yt_dlp/extractor/mediasite.py).
package mediasite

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

func (e *Extractor) Name() string { return "mediasite" }

func (e *Extractor) Domains() []string {
	return []string{"mediasite.com", "play.mediasite.com"}
}

var reMediasiteID = regexp.MustCompile(`/Play/([0-9a-fA-F]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediasiteID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMediasiteID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Mediasite из %s", u)
	}
	apiURL := u.Scheme + "://" + u.Host + "/Mediasite/PlayerService/PlayerService.svc/json/GetPlayerOptions?resourceId=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Mediasite PlayerService: %w", err)
	}
	return ParsePlayerOptionsJSON(raw, m[1], u.String())
}

type mediasiteResp struct {
	D struct {
		Presentation struct {
			Title       string  `json:"Title"`
			Description string  `json:"Description"`
			DurationMS  float64 `json:"Duration"`
			Thumbnail   string  `json:"ThumbnailUrl"`
			Streams     []struct {
				VideoUrls []struct {
					Location string `json:"Location"`
					MimeType string `json:"MimeType"`
				} `json:"VideoUrls"`
			} `json:"Streams"`
		} `json:"Presentation"`
	} `json:"d"`
}

// ParsePlayerOptionsJSON разбирает JSON GetPlayerOptions Mediasite.
func ParsePlayerOptionsJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp mediasiteResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Mediasite: %w", err)
	}
	p := resp.D.Presentation
	info := &model.VideoInfo{
		ID:          fallbackID,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.DurationMS / 1000.0,
		Thumbnail:   p.Thumbnail,
		Uploader:    "Mediasite",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mediasite",
	}
	idx := 0
	for _, st := range p.Streams {
		for _, vu := range st.VideoUrls {
			if vu.Location == "" {
				continue
			}
			proto := "https"
			manifest := ""
			if vu.MimeType == "application/x-mpegURL" {
				proto = "m3u8"
				manifest = vu.Location
			}
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("stream-%d", idx), URL: vu.Location, ManifestURL: manifest,
				Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
			})
			idx++
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Mediasite %s не найдены", fallbackID)
	}
	return info, nil
}
