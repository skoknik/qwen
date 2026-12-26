// Package goodgame — экстрактор GoodGame.ru (1-to-1 аналог yt_dlp/extractor/goodgame.py).
package goodgame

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

func (e *Extractor) Name() string { return "goodgame" }

func (e *Extractor) Domains() []string {
	return []string{"goodgame.ru", "www.goodgame.ru"}
}

var reGGChannel = regexp.MustCompile(`/channel/([^/?#]+)|/player\?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGGChannel.MatchString(u.Path) || (u.Path == "/player" && u.RawQuery != "")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGGChannel.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь канал GoodGame из %s", u)
	}
	channel := m[1]
	if channel == "" {
		channel = m[2]
	}
	apiURL := "https://api2.goodgame.ru/v2/streams/" + url.PathEscape(channel)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GoodGame API: %w", err)
	}
	return ParseStreamJSON(raw, channel, u.String())
}

type ggStream struct {
	ID      int64  `json:"id"`
	Key     string `json:"key"`
	Status  string `json:"status"`
	Channel struct {
		ID          int64  `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Thumb       string `json:"thumb"`
	} `json:"channel"`
}

// ParseStreamJSON разбирает JSON стрима GoodGame.ru.
func ParseStreamJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp ggStream
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON GoodGame: %w", err)
	}
	streamID := fallbackID
	if resp.Channel.ID > 0 {
		streamID = fmt.Sprintf("%d", resp.Channel.ID)
	} else if resp.ID > 0 {
		streamID = fmt.Sprintf("%d", resp.ID)
	}
	hlsURL := fmt.Sprintf("https://hls.goodgame.ru/hls/%s.m3u8", streamID)
	title := resp.Channel.Title
	if title == "" {
		title = resp.Key
	}
	return &model.VideoInfo{
		ID:          streamID,
		Title:       title,
		Description: resp.Channel.Description,
		Thumbnail:   resp.Channel.Thumb,
		Uploader:    resp.Key,
		IsLive:      resp.Status == "Live",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "goodgame",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hlsURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
