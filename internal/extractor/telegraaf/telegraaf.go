// Package telegraaf — экстрактор De Telegraaf telegraaf.nl (1-to-1 аналог yt_dlp/extractor/telegraaf.py).
package telegraaf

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

func (e *Extractor) Name() string { return "telegraaf" }

func (e *Extractor) Domains() []string {
	return []string{"telegraaf.nl", "www.telegraaf.nl"}
}

var reTelegraafID = regexp.MustCompile(`/video/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTelegraafID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "telegraaf"
	if m := reTelegraafID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://content.tmgvideo.nl/playlist/item=" + url.PathEscape(id) + "/playlist.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Telegraaf API: %w", err)
	}
	return ParsePlaylistJSON(raw, id, u.String())
}

type telegraafPlaylist struct {
	Items []struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"poster"`
		Locations   struct {
			Adaptive []struct {
				Src string `json:"src"`
			} `json:"adaptive"`
			Progressive []struct {
				Src    string `json:"src"`
				Height int    `json:"height"`
			} `json:"progressive"`
		} `json:"locations"`
	} `json:"items"`
}

// ParsePlaylistJSON разбирает JSON плейлиста TMG Video / De Telegraaf.
func ParsePlaylistJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var pl telegraafPlaylist
	if err := json.Unmarshal(data, &pl); err != nil {
		return nil, fmt.Errorf("разбор JSON Telegraaf: %w", err)
	}
	if len(pl.Items) == 0 {
		return nil, fmt.Errorf("элементы Telegraaf %s не найдены", id)
	}
	it := pl.Items[0]
	if it.ID != "" {
		id = it.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		Duration:    it.Duration,
		Thumbnail:   it.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telegraaf",
	}
	for i, a := range it.Locations.Adaptive {
		if a.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("telegraaf-hls-%d", i),
			URL:      a.Src,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, p := range it.Locations.Progressive {
		if p.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("telegraaf-mp4-%d", i),
			URL:      p.Src,
			Ext:      "mp4",
			Protocol: "https",
			Height:   p.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + p.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Telegraaf %s не найдены", id)
	}
	return info, nil
}
