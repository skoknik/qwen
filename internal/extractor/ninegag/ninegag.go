// Package ninegag — экстрактор 9GAG 9gag.com (1-to-1 аналог yt_dlp/extractor/ninegag.py).
package ninegag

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

func (e *Extractor) Name() string { return "ninegag" }

func (e *Extractor) Domains() []string {
	return []string{"9gag.com", "www.9gag.com", "m.9gag.com"}
}

var re9GagID = regexp.MustCompile(`/gag/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re9GagID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := re9GagID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID поста 9GAG из %s", u)
	}
	apiURL := "https://9gag.com/v1/post?id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("9GAG API: %w", err)
	}
	return ParsePostJSON(raw, m[1], u.String())
}

type gagPost struct {
	Data struct {
		Post struct {
			ID     string `json:"id"`
			Title  string `json:"title"`
			Images struct {
				Video460 struct {
					URL      string  `json:"url"`
					VP9URL   string  `json:"vp9Url"`
					Width    int     `json:"width"`
					Height   int     `json:"height"`
					Duration float64 `json:"duration"`
					HasAudio int     `json:"hasAudio"`
				} `json:"image460sv"`
				Cover struct {
					URL string `json:"url"`
				} `json:"image700"`
			} `json:"images"`
		} `json:"post"`
	} `json:"data"`
}

// ParsePostJSON разбирает JSON 9gag.com/v1/post?id=<id>.
func ParsePostJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r gagPost
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON 9GAG: %w", err)
	}
	p := r.Data.Post
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	v := p.Images.Video460
	info := &model.VideoInfo{
		ID:         id,
		Title:      p.Title,
		Duration:   v.Duration,
		Thumbnail:  p.Images.Cover.URL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ninegag",
	}
	hasAudio := v.HasAudio != 0
	if v.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "h264", URL: v.URL, Ext: "mp4", VCodec: "h264",
			Protocol: "https", Width: v.Width, Height: v.Height, HasVideo: true, HasAudio: hasAudio,
			Quality: 10000 + v.Height,
		})
	}
	if v.VP9URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "vp9", URL: v.VP9URL, Ext: "webm", VCodec: "vp9",
			Protocol: "https", Width: v.Width, Height: v.Height, HasVideo: true, HasAudio: hasAudio,
			Quality: 10000 + v.Height + 10,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки 9GAG %s не найдены", id)
	}
	return info, nil
}
