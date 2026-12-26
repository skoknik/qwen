// Package hotstar — экстрактор Disney+ Hotstar hotstar.com (1-to-1 аналог yt_dlp/extractor/hotstar.py).
package hotstar

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "hotstar" }

func (e *Extractor) Domains() []string {
	return []string{"hotstar.com", "www.hotstar.com"}
}

var reHotstarID = regexp.MustCompile(`/(\d{10})(?:/watch)?/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHotstarID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHotstarID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Hotstar из %s", u)
	}
	id := m[1]
	apiURL := "https://api.hotstar.com/play/v4/playback/content/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Hotstar API: %w", err)
	}
	return ParsePlaybackJSON(raw, id, u.String())
}

type hotstarPlayback struct {
	Data struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		Duration     int    `json:"duration"`
		PlaybackSets []struct {
			PlaybackURL string `json:"playbackUrl"`
			TagsCombo   string `json:"tagsCombination"`
		} `json:"playBackSets"`
	} `json:"data"`
}

// ParsePlaybackJSON разбирает JSON Hotstar playback v4.
func ParsePlaybackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p hotstarPlayback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Hotstar: %w", err)
	}
	title := p.Data.Title
	if title == "" {
		title = "Hotstar " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Data.Description,
		Duration:    float64(p.Data.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hotstar",
	}
	for i, s := range p.Data.PlaybackSets {
		if s.PlaybackURL == "" {
			continue
		}
		proto := "m3u8"
		if strings.Contains(s.PlaybackURL, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("hotstar-%d", i),
			URL:      s.PlaybackURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Hotstar %s не найдены", id)
	}
	return info, nil
}
