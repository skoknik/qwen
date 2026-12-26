// Package sevenplus — экстрактор 7plus 7plus.com.au (1-to-1 аналог yt_dlp/extractor/sevenplus.py).
package sevenplus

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

func (e *Extractor) Name() string { return "sevenplus" }

func (e *Extractor) Domains() []string {
	return []string{"7plus.com.au", "www.7plus.com.au"}
}

var reSevenPlusSlug = regexp.MustCompile(`^/([A-Za-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Query().Get("episode-id") != "" || reSevenPlusSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	epID := u.Query().Get("episode-id")
	if epID == "" {
		return nil, fmt.Errorf("не удалось извлечь episode-id 7plus из %s", u)
	}
	apiURL := "https://videoservice.swm.digital/playback?appId=7plus&deviceType=web&platformType=web&referenceId=" + url.QueryEscape(epID)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("7plus playback API: %w", err)
	}
	return ParsePlaybackJSON(raw, epID, u.String())
}

type sevenPlusPlayback struct {
	Media struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Sources     []struct {
			Src  string `json:"src"`
			Type string `json:"type"`
		} `json:"sources"`
	} `json:"media"`
}

// ParsePlaybackJSON разбирает JSON videoservice.swm.digital/playback.
func ParsePlaybackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p sevenPlusPlayback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON 7plus: %w", err)
	}
	dur := p.Media.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Media.Name,
		Description: p.Media.Description,
		Duration:    dur,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sevenplus",
	}
	for i, s := range p.Media.Sources {
		if s.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("7plus-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки 7plus %s не найдены", id)
	}
	return info, nil
}
