// Package hearthisat — экстрактор hearthis.at (1-to-1 аналог yt_dlp/extractor/hearthisat.py).
package hearthisat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "hearthisat" }

func (e *Extractor) Domains() []string {
	return []string{"hearthis.at", "www.hearthis.at"}
}

var reHearthisTrack = regexp.MustCompile(`^/([^/]+)/([^/?#]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHearthisTrack.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHearthisTrack.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь трека hearthis.at из %s", u)
	}
	apiURL := "https://api-v2.hearthis.at/" + url.PathEscape(m[1]) + "/" + url.PathEscape(m[2]) + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("hearthis.at API: %w", err)
	}
	return ParseTrackJSON(raw, m[2], u.String())
}

type hearthisTrack struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    string `json:"duration"`
	ArtworkURL  string `json:"artwork_url"`
	StreamURL   string `json:"stream_url"`
	DownloadURL string `json:"download_url"`
	User        struct {
		Username string `json:"username"`
	} `json:"user"`
}

// ParseTrackJSON разбирает JSON api-v2.hearthis.at/<artist>/<track>/.
func ParseTrackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var tr hearthisTrack
	if err := json.Unmarshal(data, &tr); err != nil {
		return nil, fmt.Errorf("разбор JSON hearthis.at: %w", err)
	}
	id := tr.ID
	if id == "" {
		id = fallbackID
	}
	dur, _ := strconv.Atoi(tr.Duration)
	info := &model.VideoInfo{
		ID:          id,
		Title:       tr.Title,
		Description: tr.Description,
		Uploader:    tr.User.Username,
		Duration:    float64(dur),
		Thumbnail:   tr.ArtworkURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hearthisat",
	}
	if tr.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hearthis-download",
			URL:      tr.DownloadURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if tr.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hearthis-stream",
			URL:      tr.StreamURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки hearthis.at %s не найдены", id)
	}
	return info, nil
}
