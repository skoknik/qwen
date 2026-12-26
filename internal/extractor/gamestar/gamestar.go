// Package gamestar — экстрактор GameStar / GamePro gamestar.de (1-to-1 аналог yt_dlp/extractor/gamestar.py).
package gamestar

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

func (e *Extractor) Name() string { return "gamestar" }

func (e *Extractor) Domains() []string {
	return []string{"gamestar.de", "www.gamestar.de", "gamepro.de", "www.gamepro.de"}
}

var reGSID = regexp.MustCompile(`/videos/[^/?#]+,(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GameStar из %s", u)
	}
	id := m[1]
	apiURL := "https://www.gamestar.de/_misc/videos/portal/getVideoUrl.cfm?premium=0&videoId=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GameStar API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type gsResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Streams     []struct {
		Label  string `json:"label"`
		URL    string `json:"url"`
		Height int    `json:"height"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON видео GameStar/GamePro.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp gsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON GameStar: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "GameStar",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gamestar",
	}
	for i, s := range resp.Streams {
		if s.URL == "" {
			continue
		}
		fid := s.Label
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки GameStar %s не найдены", id)
	}
	return info, nil
}
