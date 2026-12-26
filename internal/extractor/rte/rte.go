// Package rte — экстрактор RTÉ Player (Ирландия) rte.ie (1-to-1 аналог yt_dlp/extractor/rte.py).
package rte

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

func (e *Extractor) Name() string { return "rte" }

func (e *Extractor) Domains() []string {
	return []string{"rte.ie", "www.rte.ie"}
}

var reRTEID = regexp.MustCompile(`/player/(?:series|movie|show)/[^/]+/([A-Za-z0-9]+)/?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTEID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTEID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RTÉ из %s", u)
	}
	id := m[1]
	apiURL := "https://feeds.rasset.ie/rteavgen/player/playlist?format=json&itemId=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RTÉ API: %w", err)
	}
	return ParsePlaylistJSON(raw, id, u.String())
}

type rtePlaylistResp struct {
	Shows []struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Thumbnail   string  `json:"thumbnail"`
		MediaGroup  []struct {
			HLSServer string `json:"hls_server"`
			HLSURL    string `json:"hls_url"`
		} `json:"media:group"`
	} `json:"shows"`
}

// ParsePlaylistJSON разбирает ответ feeds.rasset.ie/rteavgen/player/playlist RTÉ.
func ParsePlaylistJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp rtePlaylistResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON RTÉ: %w", err)
	}
	if len(resp.Shows) == 0 {
		return nil, fmt.Errorf("эпизод RTÉ %s не найден", fallbackID)
	}
	sh := resp.Shows[0]
	id := sh.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       sh.Title,
		Description: sh.Description,
		Duration:    sh.Duration / 1000,
		Thumbnail:   sh.Thumbnail,
		Uploader:    "RTÉ",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rte",
	}
	for i, mg := range sh.MediaGroup {
		if mg.HLSURL == "" {
			continue
		}
		fullURL := mg.HLSURL
		if mg.HLSServer != "" && fullURL[0] == '/' {
			fullURL = mg.HLSServer + fullURL
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("hls-%d", i),
			URL:      fullURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки RTÉ %s не найдены", id)
	}
	return info, nil
}
