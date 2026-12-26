// Package spankbang — экстрактор SpankBang spankbang.com (1-to-1 аналог yt_dlp/extractor/spankbang.py).
package spankbang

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

func (e *Extractor) Name() string { return "spankbang" }

func (e *Extractor) Domains() []string {
	return []string{"spankbang.com", "www.spankbang.com"}
}

var reSBID = regexp.MustCompile(`/([a-z0-9]+)/(?:video|embed)/`)
var reSBStream = regexp.MustCompile(`var\s+stream_data\s*=\s*(\{.+?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSBID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSBID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID SpankBang из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка SpankBang: %w", err)
	}
	sm := reSBStream.FindSubmatch(page)
	if sm == nil {
		return nil, fmt.Errorf("stream_data SpankBang %s не найден", id)
	}
	return ParseStreamData(sm[1], id, u.String())
}

// ParseStreamData разбирает JSON stream_data SpankBang.
func ParseStreamData(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var streams map[string][]string
	if err := json.Unmarshal(data, &streams); err != nil {
		return nil, fmt.Errorf("разбор JSON SpankBang: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "SpankBang " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "spankbang",
	}
	order := []struct {
		key     string
		proto   string
		height  int
		quality int
	}{
		{"m3u8", "m3u8", 1080, 11080},
		{"4k", "https", 2160, 12160},
		{"1080p", "https", 1080, 11080},
		{"720p", "https", 720, 10720},
		{"480p", "https", 480, 10480},
		{"240p", "https", 240, 10240},
	}
	for _, spec := range order {
		urls := streams[spec.key]
		if len(urls) == 0 || urls[0] == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       spec.key,
			URL:      urls[0],
			Ext:      "mp4",
			Protocol: spec.proto,
			Height:   spec.height,
			HasVideo: true,
			HasAudio: true,
			Quality:  spec.quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SpankBang %s не найдены", id)
	}
	return info, nil
}
