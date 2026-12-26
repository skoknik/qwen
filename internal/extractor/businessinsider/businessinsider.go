// Package businessinsider — экстрактор Business Insider (1-to-1 аналог yt_dlp/extractor/businessinsider.py).
package businessinsider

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

func (e *Extractor) Name() string { return "businessinsider" }

func (e *Extractor) Domains() []string {
	return []string{"businessinsider.com", "www.businessinsider.com", "markets.businessinsider.com"}
}

var reBIJW = regexp.MustCompile(`cdn\.jwplayer\.com/v2/media/([A-Za-z0-9]{8})|data-jwplayer-id=["']([A-Za-z0-9]{8})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return len(u.Path) > 3
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Business Insider: %w", err)
	}
	m := reBIJW.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("JWPlayer ID Business Insider не найден на %s", u)
	}
	jwID := string(m[1])
	if jwID == "" {
		jwID = string(m[2])
	}
	apiURL := "https://cdn.jwplayer.com/v2/media/" + jwID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Business Insider JWPlayer API: %w", err)
	}
	return ParseJWJSON(raw, jwID, u.String())
}

type biJWResp struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Playlist    []struct {
		MediaID  string  `json:"mediaid"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Image    string  `json:"image"`
		Sources  []struct {
			File   string `json:"file"`
			Type   string `json:"type"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"sources"`
	} `json:"playlist"`
}

// ParseJWJSON разбирает JWPlayer v2 JSON для Business Insider.
func ParseJWJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp biJWResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Business Insider: %w", err)
	}
	if len(resp.Playlist) == 0 {
		return nil, fmt.Errorf("плейлист Business Insider %s пуст", fallbackID)
	}
	item := resp.Playlist[0]
	id := item.MediaID
	if id == "" {
		id = fallbackID
	}
	title := item.Title
	if title == "" {
		title = resp.Title
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: resp.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Image,
		Uploader:    "Business Insider",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "businessinsider",
	}
	for i, s := range item.Sources {
		if s.File == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/vnd.apple.mpegurl" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("bi-%d", i),
			URL:      s.File,
			Ext:      "mp4",
			Protocol: proto,
			Width:    s.Width,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Business Insider %s не найдены", id)
	}
	return info, nil
}
