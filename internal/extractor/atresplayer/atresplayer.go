// Package atresplayer — экстрактор Atresplayer atresplayer.com (1-to-1 аналог yt_dlp/extractor/atresplayer.py).
package atresplayer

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

func (e *Extractor) Name() string { return "atresplayer" }

func (e *Extractor) Domains() []string {
	return []string{"atresplayer.com", "www.atresplayer.com"}
}

var reAtresID = regexp.MustCompile(`_([a-f0-9]{24})/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAtresID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAtresID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Atresplayer из %s", u)
	}
	id := m[1]
	apiURL := "https://api.atresplayer.com/player/v1/episode/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Atresplayer API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type atresEpisode struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	Duracion    int    `json:"duracion"`
	Sources     []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParseEpisodeJSON разбирает JSON api.atresplayer.com/player/v1/episode/<id>.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep atresEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Atresplayer: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Titulo,
		Description: ep.Descripcion,
		Duration:    float64(ep.Duracion),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "atresplayer",
	}
	for i, s := range ep.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.Src, ".m3u8") || strings.Contains(s.Type, "mpegurl") {
			proto = "m3u8"
		} else if strings.Contains(s.Src, ".mpd") || strings.Contains(s.Type, "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("atres-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Atresplayer %s не найдены", id)
	}
	return info, nil
}
