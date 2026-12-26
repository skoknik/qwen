// Package piksel — экстрактор Piksel Video Platform player.piksel.com (1-to-1 аналог yt_dlp/extractor/piksel.py).
package piksel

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

func (e *Extractor) Name() string { return "piksel" }

func (e *Extractor) Domains() []string {
	return []string{"player.piksel.com", "piksel.com"}
}

var rePikselID = regexp.MustCompile(`/v/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePikselID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePikselID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Piksel из %s", u)
	}
	apiURL := "https://player.piksel.com/ws/get_program_info/v1/program/" + m[1] + "/format/json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Piksel API: %w", err)
	}
	return ParseProgramJSON(raw, m[1], u.String())
}

type pikselResp struct {
	Response struct {
		WsProgramResponse struct {
			Program struct {
				UUID        string  `json:"uuid"`
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				Thumbnail   string  `json:"thumbnailUrl"`
				Asset       struct {
					M3U8AndroidURL string `json:"m3u8AndroidURL"`
					AssetFiles     []struct {
						HTTPURL string `json:"http_url"`
						Width   int    `json:"videoWidth"`
						Height  int    `json:"videoHeight"`
					} `json:"assetFiles"`
				} `json:"asset"`
			} `json:"program"`
		} `json:"WsProgramResponse"`
	} `json:"response"`
}

// ParseProgramJSON разбирает JSON Piksel WsProgramResponse.
func ParseProgramJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp pikselResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Piksel: %w", err)
	}
	p := resp.Response.WsProgramResponse.Program
	id := p.UUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		Uploader:    "Piksel",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "piksel",
	}
	if p.Asset.M3U8AndroidURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: p.Asset.M3U8AndroidURL, ManifestURL: p.Asset.M3U8AndroidURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	for i, f := range p.Asset.AssetFiles {
		if f.HTTPURL == "" {
			continue
		}
		q := f.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("mp4-%d", i), URL: f.HTTPURL,
			Ext: "mp4", Protocol: "https", Width: f.Width, Height: f.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Piksel %s не найдены", id)
	}
	return info, nil
}
