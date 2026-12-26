// Package ntvde — экстрактор n-tv.de (1-to-1 аналог yt_dlp/extractor/ntvde.py).
package ntvde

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

func (e *Extractor) Name() string { return "ntvde" }

func (e *Extractor) Domains() []string {
	return []string{"n-tv.de", "www.n-tv.de"}
}

var reNTVDEID = regexp.MustCompile(`article(\d+)\.html`)
var reNTVDEJSON = regexp.MustCompile(`playerData\s*=\s*(\{.*?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNTVDEID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNTVDEID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID n-tv.de из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка n-tv.de: %w", err)
	}
	jm := reNTVDEJSON.FindSubmatch(page)
	if jm == nil {
		return nil, fmt.Errorf("playerData n-tv.de %s не найден", m[1])
	}
	return ParsePlayerJSON(jm[1], m[1], u.String())
}

type ntvdeResp struct {
	Headline string  `json:"headline"`
	Intro    string  `json:"intro"`
	Duration float64 `json:"duration"`
	VideoHLS string  `json:"videoM3u8"`
	VideoMP4 string  `json:"videoMp4"`
	Poster   string  `json:"poster"`
}

// ParsePlayerJSON разбирает JSON видеоплеера n-tv.de.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp ntvdeResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON n-tv.de: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Headline,
		Description: resp.Intro,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		Uploader:    "n-tv",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ntvde",
	}
	if resp.VideoHLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.VideoHLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.VideoMP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.VideoMP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки n-tv.de %s не найдены", id)
	}
	return info, nil
}
