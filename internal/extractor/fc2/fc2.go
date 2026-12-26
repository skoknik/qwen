// Package fc2 — экстрактор FC2 Video & FC2 Live video.fc2.com / live.fc2.com (1-to-1 аналог yt_dlp/extractor/fc2.py).
package fc2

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

func (e *Extractor) Name() string { return "fc2" }

func (e *Extractor) Domains() []string {
	return []string{"video.fc2.com", "live.fc2.com", "fc2.com"}
}

var reFC2ID = regexp.MustCompile(`/(?:content|a/content)/([a-zA-Z0-9]+)|^/(\d+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFC2ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reFC2ID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID FC2 из %s", u)
	}
	apiURL := "https://video.fc2.com/api/v3/videoplaylist/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("FC2 API: %w", err)
	}
	return ParsePlaylistJSON(raw, id, u.String())
}

type fc2Playlist struct {
	Status   int    `json:"status"`
	Title    string `json:"title"`
	Playlist struct {
		HQ string `json:"hq"`
		NQ string `json:"nq"`
	} `json:"playlist"`
}

// ParsePlaylistJSON разбирает JSON video.fc2.com/api/v3/videoplaylist/<id>.
func ParsePlaylistJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p fc2Playlist
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON FC2: %w", err)
	}
	title := p.Title
	if title == "" {
		title = "FC2 " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "fc2",
	}
	if p.Playlist.HQ != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "fc2-hq",
			URL:      p.Playlist.HQ,
			Ext:      "mp4",
			Protocol: "m3u8",
			Height:   720,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if p.Playlist.NQ != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "fc2-nq",
			URL:      p.Playlist.NQ,
			Ext:      "mp4",
			Protocol: "m3u8",
			Height:   480,
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки FC2 %s не найдены", id)
	}
	return info, nil
}
