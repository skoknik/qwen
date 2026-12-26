// Package tver — экстрактор TVer tver.jp (1-to-1 аналог yt_dlp/extractor/tver.py).
package tver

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

func (e *Extractor) Name() string { return "tver" }

func (e *Extractor) Domains() []string {
	return []string{"tver.jp", "www.tver.jp"}
}

var reTVerID = regexp.MustCompile(`/episodes/(ep[a-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVerID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTVerID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TVer из %s", u)
	}
	id := m[1]
	apiURL := "https://statics.tver.jp/content/episode/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVer episode API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type tverEpisode struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	SeriesTitle      string `json:"seriesTitle"`
	BroadcastDateLab string `json:"broadcastDateLabel"`
	Video            struct {
		AccountID string `json:"accountID"`
		VideoID   string `json:"videoID"`
		RefID     string `json:"videoRefID"`
		HLSURL    string `json:"hlsUrl"`
	} `json:"video"`
}

// ParseEpisodeJSON разбирает JSON-метаданные эпизода TVer.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep tverEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON TVer: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Series:      ep.SeriesTitle,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tver",
	}
	streamURL := ep.Video.HLSURL
	if streamURL == "" && ep.Video.AccountID != "" && (ep.Video.VideoID != "" || ep.Video.RefID != "") {
		vid := ep.Video.VideoID
		if vid == "" {
			vid = "ref:" + ep.Video.RefID
		}
		streamURL = fmt.Sprintf("https://edge.api.brightcove.com/playback/v1/accounts/%s/videos/%s", ep.Video.AccountID, vid)
	}
	if streamURL != "" {
		proto := "https"
		if strings.Contains(streamURL, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "tver-hls",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TVer %s не найдены", id)
	}
	return info, nil
}
