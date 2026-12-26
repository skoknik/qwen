// Package playtvak — экстрактор Playtvak.cz (Чехия) playtvak.cz / idnes.tv (1-to-1 аналог yt_dlp/extractor/playtvak.py).
package playtvak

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

func (e *Extractor) Name() string { return "playtvak" }

func (e *Extractor) Domains() []string {
	return []string{"playtvak.cz", "www.playtvak.cz", "tv.idnes.cz"}
}

var rePlaytvakID = regexp.MustCompile(`\.V(\d{6}_\d{6}_[a-z0-9_]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePlaytvakID.MatchString(u.Path) || u.Query().Get("idvideo") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("idvideo")
	if id == "" {
		if m := rePlaytvakID.FindStringSubmatch(u.Path); m != nil {
			id = "V" + m[1]
		} else {
			id = "playtvak"
		}
	}
	apiURL := fmt.Sprintf("https://servix.idnes.cz/media/video.aspx?idvideo=%s&type=js", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Playtvak: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type ptItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Length      float64 `json:"length"`
	Image       string  `json:"image"`
	Video       []struct {
		File    string `json:"file"`
		Format  string `json:"format"`
		Quality string `json:"quality"`
	} `json:"video"`
}

// ParseVideoJSON разбирает JSON-метаданные Playtvak / iDNES.tv.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v ptItem
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Playtvak: %w", err)
	}
	var formats []model.Format
	for i, s := range v.Video {
		if s.File == "" {
			continue
		}
		ext := s.Format
		if ext == "" {
			ext = "mp4"
		}
		proto := "https"
		if ext == "apple" || ext == "m3u8" {
			ext = "m3u8"
			proto = "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("playtvak-%d", i),
			URL:      s.File,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Playtvak %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Playtvak " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Length,
		Thumbnail:   v.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "playtvak",
		Formats:     formats,
	}, nil
}
