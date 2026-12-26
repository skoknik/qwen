// Package vk — экстрактор VK Видео (аналог yt_dlp/extractor/vk.py).
package vk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string      { return "vk" }
func (e *Extractor) Domains() []string { return []string{"vk.com", "vkvideo.ru", "m.vk.com"} }

var reVideoID = regexp.MustCompile(`(?:video|clip)(-?\d+_\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео VK из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы VK: %w", err)
	}
	return ParsePlayerHTML(string(raw), id, u.String())
}

// ParsePlayerHTML извлекает playerParams / mp4-ссылки и HLS со страницы VK Video.
func ParsePlayerHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	var rawParams []byte
	for _, marker := range []string{"var playerParams", `"params":[`} {
		if b, err := utils.ExtractJSONObject(html, marker); err == nil {
			rawParams = b
			break
		}
	}
	if len(rawParams) == 0 {
		return nil, fmt.Errorf("параметры плеера VK не найдены (возможно требуется --cookies)")
	}

	var p map[string]any
	if err := json.Unmarshal(rawParams, &p); err != nil {
		return nil, fmt.Errorf("разбор параметров плеера VK: %w", err)
	}
	// Если обёрнуто в {"params":[{...}]}
	if arr, ok := p["params"].([]any); ok && len(arr) > 0 {
		if inner, ok := arr[0].(map[string]any); ok {
			p = inner
		}
	}

	title, _ := p["md_title"].(string)
	if title == "" {
		title = "VK Video " + id
	}
	author, _ := p["md_author"].(string)
	dur, _ := p["duration"].(float64)
	thumb, _ := p["jpg"].(string)

	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "vk",
		Duration:   dur,
		Uploader:   author,
		Thumbnail:  thumb,
	}

	for k, v := range p {
		s, ok := v.(string)
		if !ok || s == "" {
			continue
		}
		if strings.HasPrefix(k, "url") {
			h, err := strconv.Atoi(strings.TrimPrefix(k, "url"))
			if err != nil {
				continue
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       k,
				URL:      s,
				Ext:      "mp4",
				VCodec:   "h264",
				ACodec:   "aac",
				Protocol: "https",
				Height:   h,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + h + 150,
				Label:    fmt.Sprintf("%dp mp4", h),
			})
		} else if k == "hls" || k == "hls_ondemand" {
			info.Formats = append(info.Formats, model.Format{
				ID:          k,
				URL:         s,
				ManifestURL: s,
				Ext:         "mp4",
				Protocol:    "m3u8",
				HasVideo:    true,
				HasAudio:    true,
				Quality:     10600,
				Label:       "VK HLS",
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы VK Video не найдены")
	}
	return info, nil
}
