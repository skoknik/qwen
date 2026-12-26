// Package rockstargames — экстрактор трейлеров Rockstar Games rockstargames.com (1-to-1 аналог yt_dlp/extractor/rockstargames.py).
package rockstargames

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

func (e *Extractor) Name() string { return "rockstargames" }

func (e *Extractor) Domains() []string {
	return []string{"rockstargames.com", "www.rockstargames.com"}
}

var reRockstarID = regexp.MustCompile(`/videos/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRockstarID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRockstarID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Rockstar Games из %s", u)
	}
	apiURL := "https://www.rockstargames.com/videos/get-video.json?id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Rockstar Games API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type rockstarResp struct {
	Video struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Screencap   string `json:"screencap"`
		Files       []struct {
			Src        string `json:"src"`
			Resolution string `json:"resolution"`
		} `json:"files_processed"`
	} `json:"video"`
}

// ParseVideoJSON разбирает JSON get-video.json Rockstar Games.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r rockstarResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Rockstar Games: %w", err)
	}
	id := fallbackID
	if r.Video.ID > 0 {
		id = fmt.Sprintf("%d", r.Video.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Video.Title,
		Description: r.Video.Description,
		Thumbnail:   r.Video.Screencap,
		Uploader:    "Rockstar Games",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rockstargames",
	}
	for i, f := range r.Video.Files {
		if f.Src == "" {
			continue
		}
		h := 720
		fmt.Sscanf(f.Resolution, "%dp", &h)
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("rg-%d", i), URL: f.Src,
			Ext: "mp4", Protocol: "https", Height: h, HasVideo: true, HasAudio: true,
			Quality: 10000 + h,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("файлы видео Rockstar Games %s не найдены", id)
	}
	return info, nil
}
