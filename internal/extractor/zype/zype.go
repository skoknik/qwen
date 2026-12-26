// Package zype — экстрактор Zype OTT player.zype.com (1-to-1 аналог yt_dlp/extractor/zype.py).
package zype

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

func (e *Extractor) Name() string { return "zype" }

func (e *Extractor) Domains() []string {
	return []string{"player.zype.com", "zype.com"}
}

var reZypeID = regexp.MustCompile(`/embed/([0-9a-fA-F]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZypeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reZypeID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Zype из %s", u)
	}
	apiURL := "https://player.zype.com/embed/" + m[1] + ".json"
	if u.RawQuery != "" {
		apiURL += "?" + u.RawQuery
	}
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Zype Player API: %w", err)
	}
	return ParsePlayerJSON(raw, m[1], u.String())
}

type zypeResp struct {
	Response struct {
		Video struct {
			ID          string  `json:"_id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Thumbnails  []struct {
				URL string `json:"url"`
			} `json:"thumbnails"`
		} `json:"video"`
		Body struct {
			Outputs []struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"outputs"`
		} `json:"body"`
	} `json:"response"`
}

// ParsePlayerJSON разбирает JSON ответа Zype Player API.
func ParsePlayerJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp zypeResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Zype: %w", err)
	}
	v := resp.Response.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	var thumb string
	if len(v.Thumbnails) > 0 {
		thumb = v.Thumbnails[0].URL
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   thumb,
		Uploader:    "Zype",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "zype",
	}
	for i, out := range resp.Response.Body.Outputs {
		if out.URL == "" {
			continue
		}
		fid := out.Name
		if fid == "" {
			fid = fmt.Sprintf("out-%d", i)
		}
		proto := "https"
		manifest := ""
		if out.Name == "m3u8" || out.Name == "hls" {
			proto = "m3u8"
			manifest = out.URL
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: out.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Zype %s не найдены", id)
	}
	return info, nil
}
