// Package mediaklikk — экстрактор MédiaKlikk (Венгрия) mediaklikk.hu (1-to-1 аналог yt_dlp/extractor/mediaklikk.py).
package mediaklikk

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

func (e *Extractor) Name() string { return "mediaklikk" }

func (e *Extractor) Domains() []string {
	return []string{"mediaklikk.hu", "www.mediaklikk.hu", "m4sport.hu", "hirado.hu", "petofilive.hu"}
}

var reMKPath = regexp.MustCompile(`/video/\d{4}/\d{2}/\d{2}/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMKPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMKPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug MédiaKlikk из %s", u)
	}
	apiURL := "https://player.mediaklikk.hu/playernew/player.php?video=" + url.QueryEscape(m[1]) + "&json=1"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MédiaKlikk API: %w", err)
	}
	return ParsePlayerJSON(raw, m[1], u.String())
}

type mkPlayer struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	Playlist []struct {
		File string `json:"file"`
		Type string `json:"type"`
	} `json:"playlist"`
}

// ParsePlayerJSON разбирает JSON плеера player.mediaklikk.hu.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p mkPlayer
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON MédiaKlikk: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      p.Title,
		Duration:   p.Duration,
		Thumbnail:  p.Poster,
		Uploader:   "MédiaKlikk",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mediaklikk",
	}
	for i, pl := range p.Playlist {
		if pl.File == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("mk-%d", i), URL: pl.File, ManifestURL: pl.File,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MédiaKlikk %s не найдены", id)
	}
	return info, nil
}
