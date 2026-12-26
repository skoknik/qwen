// Package noodlemagazine — экстрактор NoodleMagazine noodlemagazine.com (1-to-1 аналог yt_dlp/extractor/noodlemagazine.py).
package noodlemagazine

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

func (e *Extractor) Name() string { return "noodlemagazine" }

func (e *Extractor) Domains() []string {
	return []string{"noodlemagazine.com", "www.noodlemagazine.com"}
}

var (
	reNoodleID       = regexp.MustCompile(`/watch/(-?\d+_\d+)`)
	reNoodlePlaylist = regexp.MustCompile(`(?s)window\.playlist\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNoodleID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "noodlemagazine"
	if m := reNoodleID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NoodleMagazine: %w", err)
	}
	if m := reNoodlePlaylist.FindStringSubmatch(body); m != nil {
		return ParsePlaylistJSON(m[1], id, u.String())
	}
	return ParsePlaylistJSON(body, id, u.String())
}

type noodlePlaylist struct {
	Title   string `json:"title"`
	Image   string `json:"image"`
	Sources []struct {
		File  string `json:"file"`
		Label string `json:"label"`
		Type  string `json:"type"`
	} `json:"sources"`
}

// ParsePlaylistJSON разбирает JSON-объект window.playlist NoodleMagazine.
func ParsePlaylistJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var pl noodlePlaylist
	if err := json.Unmarshal([]byte(raw), &pl); err != nil {
		return nil, fmt.Errorf("разбор JSON NoodleMagazine: %w", err)
	}
	var formats []model.Format
	for i, s := range pl.Sources {
		if strings.TrimSpace(s.File) == "" {
			continue
		}
		ext, proto := "mp4", "https"
		if strings.Contains(s.File, ".m3u8") {
			ext, proto = "m3u8", "m3u8_native"
		}
		label := strings.TrimSpace(s.Label)
		if label == "" {
			label = fmt.Sprintf("%d", i+1)
		}
		formats = append(formats, model.Format{
			ID:       "noodlemagazine-" + label,
			URL:      s.File,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*50,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки NoodleMagazine %s не найдены", id)
	}
	title := strings.TrimSpace(pl.Title)
	if title == "" {
		title = "NoodleMagazine " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  pl.Image,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "noodlemagazine",
		Formats:    formats,
	}, nil
}
