// Package msn — экстрактор MSN Video msn.com (1-to-1 аналог yt_dlp/extractor/msn.py).
package msn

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

func (e *Extractor) Name() string { return "msn" }

func (e *Extractor) Domains() []string {
	return []string{"msn.com", "www.msn.com"}
}

var reMSNID = regexp.MustCompile(`/(?:vi|ar)-([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMSNID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMSNID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MSN из %s", u)
	}
	apiURL := "https://assets.msn.com/content/view/v2/Detail/en-us/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MSN API: %w", err)
	}
	return ParseDetailJSON(raw, m[1], u.String())
}

type msnDetail struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Abstract        string  `json:"abstract"`
	DurationSecs    float64 `json:"durationSecs"`
	ProviderName    string  `json:"providerName"`
	ExternalVideo   struct {
		ThumbnailURL string `json:"thumbnailUrl"`
		Files        []struct {
			FormatCode string `json:"formatCode"`
			URL        string `json:"url"`
			Width      int    `json:"width"`
			Height     int    `json:"height"`
		} `json:"files"`
	} `json:"externalVideoFiles"`
}

// ParseDetailJSON разбирает JSON assets.msn.com Detail API.
func ParseDetailJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var d msnDetail
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("разбор JSON MSN: %w", err)
	}
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	uploader := d.ProviderName
	if uploader == "" {
		uploader = "MSN"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Abstract,
		Duration:    d.DurationSecs,
		Thumbnail:   d.ExternalVideo.ThumbnailURL,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "msn",
	}
	for i, f := range d.ExternalVideo.Files {
		if f.URL == "" {
			continue
		}
		fid := f.FormatCode
		if fid == "" {
			fid = fmt.Sprintf("f-%d", i)
		}
		proto := "https"
		manifest := ""
		if f.FormatCode == "1004" || f.FormatCode == "hls" {
			proto = "m3u8"
			manifest = f.URL
		}
		q := f.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: f.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Width: f.Width, Height: f.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MSN %s не найдены", id)
	}
	return info, nil
}
