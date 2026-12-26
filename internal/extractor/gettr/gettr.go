// Package gettr — экстрактор GETTR gettr.com (1-to-1 аналог yt_dlp/extractor/gettr.py).
package gettr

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

func (e *Extractor) Name() string { return "gettr" }

func (e *Extractor) Domains() []string {
	return []string{"gettr.com", "www.gettr.com"}
}

var reGettrID = regexp.MustCompile(`/(?:post|streaming)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGettrID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGettrID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GETTR из %s", u)
	}
	id := m[1]
	apiURL := "https://api.gettr.com/u/post/" + url.PathEscape(id) + "?incl=poststats|userinfo"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GETTR API: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type gettrResp struct {
	Result struct {
		Data struct {
			ID       string  `json:"_id"`
			Txt      string  `json:"txt"`
			UID      string  `json:"uid"`
			Vid      string  `json:"vid"`
			MainImg  string  `json:"main"`
			Duration float64 `json:"vid_dur"`
			Width    int     `json:"vid_wid"`
			Height   int     `json:"vid_hgt"`
		} `json:"data"`
	} `json:"result"`
}

// ParsePostJSON разбирает JSON api.gettr.com/u/post/<id>.
func ParsePostJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp gettrResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON GETTR: %w", err)
	}
	d := resp.Result.Data
	if d.Vid == "" {
		return nil, fmt.Errorf("видео GETTR %s не найдено", fallbackID)
	}
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	videoURL := d.Vid
	if !strings.HasPrefix(videoURL, "http") {
		videoURL = "https://media.gettr.com/" + strings.TrimPrefix(videoURL, "/")
	}
	proto := "https"
	if strings.Contains(videoURL, ".m3u8") {
		proto = "m3u8"
	}
	title := d.Txt
	if title == "" {
		title = "GETTR " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   d.UID,
		Duration:   d.Duration,
		Thumbnail:  d.MainImg,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gettr",
		Formats: []model.Format{{
			ID:       proto,
			URL:      videoURL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    d.Width,
			Height:   d.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
