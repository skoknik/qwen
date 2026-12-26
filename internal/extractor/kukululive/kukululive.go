// Package kukululive — экстрактор KukuluLIVE live.erinn.biz (1-to-1 аналог yt_dlp/extractor/kukululive.py).
package kukululive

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

func (e *Extractor) Name() string { return "kukululive" }

func (e *Extractor) Domains() []string {
	return []string{"live.erinn.biz", "kukulu.erinn.biz"}
}

var reKukuluPath = regexp.MustCompile(`/live\.php|/timeshift\.php`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKukuluPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.RawQuery
	if id == "" {
		id = "kukululive"
	}
	apiURL := fmt.Sprintf("https://live.erinn.biz/api/stream?%s", u.RawQuery)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("KukuluLIVE: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type kukuluStream struct {
	Title     string `json:"title"`
	Channel   string `json:"channel"`
	IsLive    bool   `json:"is_live"`
	HLSURL    string `json:"hls_url"`
	Thumbnail string `json:"thumbnail"`
}

// ParseStreamJSON разбирает JSON-метаданные трансляции KukuluLIVE.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s kukuluStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON KukuluLIVE: %w", err)
	}
	if s.HLSURL == "" {
		return nil, fmt.Errorf("поток KukuluLIVE %s не найден", id)
	}
	title := s.Title
	if title == "" {
		title = "KukuluLIVE " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Channel,
		Thumbnail:  s.Thumbnail,
		IsLive:     s.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "kukululive",
		Formats: []model.Format{{
			ID:       "kukululive-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
