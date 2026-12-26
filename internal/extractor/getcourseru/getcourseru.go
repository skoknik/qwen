// Package getcourseru — экстрактор GetCourse (Россия) getcourse.ru (1-to-1 аналог yt_dlp/extractor/getcourseru.py).
package getcourseru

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

func (e *Extractor) Name() string { return "getcourseru" }

func (e *Extractor) Domains() []string {
	return []string{"getcourse.ru", "player.getcourse.ru", "vh.getcourse.ru"}
}

var (
	reGetCoursePath = regexp.MustCompile(`/(?:pl/fileservice/video/player|player/[^/]+)`)
	reGetCourseCfg  = regexp.MustCompile(`(?s)window\.configs\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGetCoursePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("GetCourse HTML: %w", err)
	}
	m := reGetCourseCfg.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("конфигурация плеера GetCourse не найдена на %s", u)
	}
	return ParsePlayerConfigJSON(m[1], u.Query().Get("v"), u.String())
}

type getCourseCfg struct {
	VideoHash     string  `json:"videoHash"`
	Title         string  `json:"title"`
	Duration      float64 `json:"duration"`
	Poster        string  `json:"poster"`
	MasterPlaylist string `json:"masterPlaylistUrl"`
}

// ParsePlayerConfigJSON разбирает JSON window.configs плеера GetCourse.
func ParsePlayerConfigJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg getCourseCfg
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON GetCourse: %w", err)
	}
	id := cfg.VideoHash
	if id == "" {
		id = fallbackID
	}
	if id == "" {
		id = "getcourse"
	}
	title := cfg.Title
	if title == "" {
		title = "GetCourse " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   cfg.Duration,
		Thumbnail:  cfg.Poster,
		Uploader:   "GetCourse",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "getcourseru",
	}
	if cfg.MasterPlaylist != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: cfg.MasterPlaylist, ManifestURL: cfg.MasterPlaylist,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("плейлист GetCourse %s не найден", id)
	}
	return info, nil
}
