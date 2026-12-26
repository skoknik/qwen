// Package brightcove — экстрактор Brightcove players.brightcove.net (1-to-1 аналог yt_dlp/extractor/brightcove.py).
package brightcove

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

func (e *Extractor) Name() string { return "brightcove" }

func (e *Extractor) Domains() []string {
	return []string{"players.brightcove.net", "link.brightcove.com", "bcove.video"}
}

var reBrightcoveAccount = regexp.MustCompile(`^/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBrightcoveAccount.MatchString(u.Path) && u.Query().Get("videoId") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBrightcoveAccount.FindStringSubmatch(u.Path)
	videoID := u.Query().Get("videoId")
	if m == nil || videoID == "" {
		return nil, fmt.Errorf("не удалось извлечь accountId/videoId Brightcove из %s", u)
	}
	accountID := m[1]
	apiURL := fmt.Sprintf("https://edge.api.brightcove.com/playback/v1/accounts/%s/videos/%s", accountID, url.PathEscape(videoID))
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Brightcove Playback API: %w", err)
	}
	return ParsePlaybackJSON(raw, videoID, u.String())
}

type brightcovePlayback struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Poster      string `json:"poster"`
	Sources     []struct {
		Src       string `json:"src"`
		Type      string `json:"type"`
		Container string `json:"container"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		AvgRate   int    `json:"avg_bitrate"`
	} `json:"sources"`
}

// ParsePlaybackJSON разбирает JSON edge.api.brightcove.com/playback/v1.
func ParsePlaybackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p brightcovePlayback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Brightcove: %w", err)
	}
	if p.ID != "" {
		id = p.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Name,
		Description: p.Description,
		Duration:    float64(p.Duration) / 1000,
		Thumbnail:   p.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "brightcove",
	}
	for i, s := range p.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.Type, "mpegurl") || strings.Contains(s.Src, ".m3u8") {
			proto = "m3u8"
		} else if strings.Contains(s.Type, "dash") || strings.Contains(s.Src, ".mpd") {
			proto = "dash"
		}
		ext := strings.ToLower(s.Container)
		if ext == "" || ext == "m2ts" {
			ext = "mp4"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("bc-%d", i),
			URL:      s.Src,
			Ext:      ext,
			Protocol: proto,
			Width:    s.Width,
			Height:   s.Height,
			TBR:      float64(s.AvgRate) / 1000.0,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Brightcove %s не найдены", id)
	}
	return info, nil
}
