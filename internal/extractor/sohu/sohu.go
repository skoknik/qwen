// Package sohu — экстрактор Sohu TV tv.sohu.com / my.tv.sohu.com (1-to-1 аналог yt_dlp/extractor/sohu.py).
package sohu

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

func (e *Extractor) Name() string { return "sohu" }

func (e *Extractor) Domains() []string {
	return []string{"tv.sohu.com", "my.tv.sohu.com", "film.sohu.com"}
}

var reSohuID = regexp.MustCompile(`/v/([A-Za-z0-9=]+)\.html|/(\d+)\.shtml`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSohuID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reSohuID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Sohu из %s", u)
	}
	apiURL := "https://hot.vrs.sohu.com/vrs_flash.action?vid=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sohu VRS API: %w", err)
	}
	return ParseVRSJSON(raw, id, u.String())
}

type sohuVRS struct {
	Data struct {
		TVName      string  `json:"tvName"`
		TotalDur    float64 `json:"totalDuration"`
		CoverImg    string  `json:"coverImg"`
		HLSURL      string  `json:"hlsUrl"`
		ClipsURL    []string `json:"clipsURL"`
		Width       int     `json:"width"`
		Height      int     `json:"height"`
	} `json:"data"`
}

// ParseVRSJSON разбирает JSON hot.vrs.sohu.com/vrs_flash.action.
func ParseVRSJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r sohuVRS
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Sohu: %w", err)
	}
	d := r.Data
	info := &model.VideoInfo{
		ID:         id,
		Title:      d.TVName,
		Duration:   d.TotalDur,
		Thumbnail:  d.CoverImg,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sohu",
	}
	if d.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "sohu-hls",
			URL:      d.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			Width:    d.Width,
			Height:   d.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + d.Height,
		})
	}
	for i, u := range d.ClipsURL {
		if u == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("sohu-clip-%d", i),
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			Width:    d.Width,
			Height:   d.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + d.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sohu %s не найдены", id)
	}
	return info, nil
}
