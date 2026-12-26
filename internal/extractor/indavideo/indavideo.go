// Package indavideo — экстрактор Indavideo (Венгрия) indavideo.hu (1-to-1 аналог yt_dlp/extractor/indavideo.py).
package indavideo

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

func (e *Extractor) Name() string { return "indavideo" }

func (e *Extractor) Domains() []string {
	return []string{"indavideo.hu", "www.indavideo.hu", "embed.indavideo.hu"}
}

var reIndaHash = regexp.MustCompile(`/video/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIndaHash.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIndaHash.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Indavideo из %s", u)
	}
	apiURL := "https://amfphp.indavideo.hu/SYm0json.php/player.playerHandler.getVideoData/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Indavideo API: %w", err)
	}
	return ParseVideoDataJSON(raw, m[1], u.String())
}

type indaResp struct {
	Data struct {
		ID          string            `json:"id"`
		Title       string            `json:"title"`
		Description string            `json:"description"`
		Length      float64           `json:"length"`
		UserName    string            `json:"user_name"`
		Thumbnails  []string          `json:"thumbnails"`
		VideoFiles  map[string]string `json:"video_files"`
	} `json:"data"`
}

// ParseVideoDataJSON разбирает JSON Indavideo playerHandler API.
func ParseVideoDataJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp indaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Indavideo: %w", err)
	}
	d := resp.Data
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	uploader := d.UserName
	if uploader == "" {
		uploader = "Indavideo"
	}
	var thumb string
	if len(d.Thumbnails) > 0 {
		thumb = d.Thumbnails[0]
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Duration:    d.Length,
		Thumbnail:   thumb,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "indavideo",
	}
	for res, u := range d.VideoFiles {
		if u == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: res, URL: u,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Indavideo %s не найдены", id)
	}
	return info, nil
}
