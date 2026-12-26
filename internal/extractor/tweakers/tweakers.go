// Package tweakers — экстрактор Tweakers tweakers.net (1-to-1 аналог yt_dlp/extractor/tweakers.py).
package tweakers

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

func (e *Extractor) Name() string { return "tweakers" }

func (e *Extractor) Domains() []string {
	return []string{"tweakers.net", "www.tweakers.net"}
}

var reTweakersID = regexp.MustCompile(`/video/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTweakersID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tweakers"
	if m := reTweakersID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://tweakers.net/video/s1playlist/" + url.PathEscape(id) + "/1920x1080/playlist.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Tweakers API: %w", err)
	}
	return ParsePlaylistJSON(raw, id, u.String())
}

type tweakersPlaylist struct {
	Items []struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"poster"`
		Locations   struct {
			Progressive []struct {
				Src    string `json:"src"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"progressive"`
		} `json:"locations"`
	} `json:"items"`
}

// ParsePlaylistJSON разбирает JSON видеоплейлиста Tweakers.
func ParsePlaylistJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var pl tweakersPlaylist
	if err := json.Unmarshal(data, &pl); err != nil {
		return nil, fmt.Errorf("разбор JSON Tweakers: %w", err)
	}
	if len(pl.Items) == 0 {
		return nil, fmt.Errorf("видео Tweakers %s не найдено", id)
	}
	it := pl.Items[0]
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		Duration:    it.Duration,
		Thumbnail:   it.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tweakers",
	}
	for i, p := range it.Locations.Progressive {
		if p.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tweakers-%d", i),
			URL:      p.Src,
			Ext:      "mp4",
			Protocol: "https",
			Width:    p.Width,
			Height:   p.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + p.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Tweakers %s не найдены", id)
	}
	return info, nil
}
