// Package rumble — экстрактор Rumble (1-to-1 аналог yt_dlp/extractor/rumble.py).
package rumble

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "rumble" }

func (e *Extractor) Domains() []string {
	return []string{"rumble.com"}
}

var (
	reVideoSlug = regexp.MustCompile(`^/v([0-9a-z]+)`)
	reEmbedID   = regexp.MustCompile(`"embedUrl"\s*:\s*"https://rumble\.com/embed/(v[0-9a-z]+)/?"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	pageRaw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Rumble: %w", err)
	}
	m := reEmbedID.FindStringSubmatch(string(pageRaw))
	if m == nil {
		return nil, fmt.Errorf("не найден embedId Rumble на странице %s", u)
	}
	embedID := m[1]
	apiURL := "https://rumble.com/embedJS/u3/?request=video&ver=2&v=" + embedID
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{
		"Referer": u.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка Rumble embedJS: %w", err)
	}
	return ParseEmbedJS(raw, embedID, u.String())
}

type embedResp struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Image    string  `json:"i"`
	Author   struct {
		Name string `json:"name"`
	} `json:"author"`
	UA struct {
		MP4 map[string]struct {
			URL  string `json:"url"`
			Meta struct {
				Bitrate float64 `json:"bitrate"`
				Size    int64   `json:"size"`
				W       int     `json:"w"`
				H       int     `json:"h"`
			} `json:"meta"`
		} `json:"mp4"`
		HLS map[string]struct {
			URL string `json:"url"`
		} `json:"hls"`
	} `json:"ua"`
}

// ParseEmbedJS разбирает JSON ответа /embedJS/u3/ Rumble.
func ParseEmbedJS(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var er embedResp
	if err := json.Unmarshal(data, &er); err != nil {
		return nil, fmt.Errorf("разбор JSON Rumble: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      er.Title,
		Duration:   er.Duration,
		Thumbnail:  er.Image,
		Uploader:   er.Author.Name,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rumble",
	}

	for q, item := range er.UA.MP4 {
		if item.URL == "" {
			continue
		}
		h := item.Meta.H
		if h == 0 {
			h, _ = strconv.Atoi(q)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-" + q,
			URL:      item.URL,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Width:    item.Meta.W,
			Height:   h,
			TBR:      item.Meta.Bitrate,
			Filesize: item.Meta.Size,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h + 100,
			Label:    q + "p",
		})
	}
	for k, hls := range er.UA.HLS {
		if hls.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls-" + k,
			URL:         hls.URL,
			ManifestURL: hls.URL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10500,
			Label:       "HLS " + k,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы Rumble не найдены")
	}
	return info, nil
}
