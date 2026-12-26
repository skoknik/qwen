// Package wykop — экстрактор Wykop (Польша) wykop.pl (1-to-1 аналог yt_dlp/extractor/wykop.py).
package wykop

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

func (e *Extractor) Name() string { return "wykop" }

func (e *Extractor) Domains() []string {
	return []string{"wykop.pl", "www.wykop.pl"}
}

var reWykopID = regexp.MustCompile(`/(?:link|wpis)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWykopID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWykopID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Wykop из %s", u)
	}
	apiURL := "https://wykop.pl/api/v3/links/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Wykop API: %w", err)
	}
	return ParseItemJSON(raw, m[1], u.String())
}

type wykopResp struct {
	Data struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Author      struct {
			Username string `json:"username"`
		} `json:"author"`
		Media struct {
			Embed struct {
				URL       string `json:"url"`
				Thumbnail string `json:"thumbnail"`
			} `json:"embed"`
		} `json:"media"`
	} `json:"data"`
}

// ParseItemJSON разбирает JSON записи Wykop API v3.
func ParseItemJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp wykopResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Wykop: %w", err)
	}
	d := resp.Data
	id := fallbackID
	if d.ID > 0 {
		id = fmt.Sprintf("%d", d.ID)
	}
	uploader := d.Author.Username
	if uploader == "" {
		uploader = "Wykop"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Thumbnail:   d.Media.Embed.Thumbnail,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wykop",
	}
	if d.Media.Embed.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "embed", URL: d.Media.Embed.URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиа Wykop %s не найдено", id)
	}
	return info, nil
}
