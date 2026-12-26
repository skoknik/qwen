// Package jamendo — экстрактор Jamendo jamendo.com (1-to-1 аналог yt_dlp/extractor/jamendo.py).
package jamendo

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

func (e *Extractor) Name() string { return "jamendo" }

func (e *Extractor) Domains() []string {
	return []string{"jamendo.com", "www.jamendo.com"}
}

var reJamendoTrack = regexp.MustCompile(`/track/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJamendoTrack.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reJamendoTrack.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID трека Jamendo из %s", u)
	}
	id := m[1]
	apiURL := "https://www.jamendo.com/api/tracks?id[]=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Jamendo API: %w", err)
	}
	return ParseTrackJSON(raw, id, u.String())
}

type jamendoTrack struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	ArtistName string `json:"artistName"`
	AlbumName  string `json:"albumName"`
	Duration   int    `json:"duration"`
	Image      string `json:"image"`
	Stream     struct {
		MP3  string `json:"mp3"`
		OGG  string `json:"ogg"`
		FLAC string `json:"flac"`
	} `json:"stream"`
}

// ParseTrackJSON разбирает JSON-массив треков Jamendo API.
func ParseTrackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var tracks []jamendoTrack
	if err := json.Unmarshal(data, &tracks); err != nil {
		return nil, fmt.Errorf("разбор JSON Jamendo: %w", err)
	}
	if len(tracks) == 0 {
		return nil, fmt.Errorf("трек Jamendo %s не найден", id)
	}
	tr := tracks[0]
	info := &model.VideoInfo{
		ID:         id,
		Title:      tr.Name,
		Uploader:   tr.ArtistName,
		Artist:     tr.ArtistName,
		Track:      tr.Name,
		Album:      tr.AlbumName,
		Duration:   float64(tr.Duration),
		Thumbnail:  tr.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "jamendo",
	}
	if tr.Stream.FLAC != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "jamendo-flac",
			URL:      tr.Stream.FLAC,
			Ext:      "flac",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1000,
		})
	}
	if tr.Stream.OGG != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "jamendo-ogg",
			URL:      tr.Stream.OGG,
			Ext:      "ogg",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		})
	}
	if tr.Stream.MP3 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "jamendo-mp3",
			URL:      tr.Stream.MP3,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		info.Formats = append(info.Formats, model.Format{
			ID:       "jamendo-mp3-default",
			URL:      "https://mp3l.jamendo.com/?trackid=" + id + "&format=mp31",
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  96,
		})
	}
	return info, nil
}
