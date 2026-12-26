// Package xhamster — экстрактор XHamster xhamster.com (1-to-1 аналог yt_dlp/extractor/xhamster.py).
package xhamster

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

func (e *Extractor) Name() string { return "xhamster" }

func (e *Extractor) Domains() []string {
	return []string{"xhamster.com", "www.xhamster.com", "m.xhamster.com"}
}

var reXHID = regexp.MustCompile(`/videos/[^/?#]+-([0-9a-zA-Z]+)(?:/|$)`)
var reXHInitials = regexp.MustCompile(`window\.initials\s*=\s*(\{.+?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXHID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reXHID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID XHamster из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка XHamster: %w", err)
	}
	im := reXHInitials.FindSubmatch(page)
	if im == nil {
		return nil, fmt.Errorf("window.initials XHamster %s не найден", id)
	}
	return ParseInitialsJSON(im[1], id, u.String())
}

type xhInitials struct {
	VideoModel struct {
		ID       string  `json:"idHashSlug"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		ThumbURL string  `json:"thumbURL"`
		Sources  struct {
			MP4 map[string]string `json:"mp4"`
		} `json:"sources"`
	} `json:"videoModel"`
	XPlayerSettings struct {
		Sources struct {
			HLS struct {
				H264 struct {
					URL string `json:"url"`
				} `json:"h264"`
			} `json:"hls"`
		} `json:"sources"`
	} `json:"xplayerSettings"`
}

// ParseInitialsJSON разбирает JSON window.initials XHamster.
func ParseInitialsJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp xhInitials
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON XHamster: %w", err)
	}
	vm := resp.VideoModel
	id := vm.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      vm.Title,
		Duration:   vm.Duration,
		Thumbnail:  vm.ThumbURL,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "xhamster",
	}
	if hls := resp.XPlayerSettings.Sources.HLS.H264.URL; hls != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      hls,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for label, streamURL := range vm.Sources.MP4 {
		if streamURL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-" + label,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки XHamster %s не найдены", id)
	}
	return info, nil
}
