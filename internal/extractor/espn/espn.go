// Package espn — экстрактор ESPN espn.com (1-to-1 аналог yt_dlp/extractor/espn.py).
package espn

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

func (e *Extractor) Name() string { return "espn" }

func (e *Extractor) Domains() []string {
	return []string{"espn.com", "espn.go.com", "espncricinfo.com"}
}

var reESPNID = regexp.MustCompile(`(?:/video/clip|/watch/player).*?(?:id[=/]|/)(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reESPNID.MatchString(u.RequestURI())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reESPNID.FindStringSubmatch(u.RequestURI())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь clip ID ESPN из %s", u)
	}
	id := m[1]
	apiURL := "https://api-app.espn.com/v1/video/clips/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ESPN Video API: %w", err)
	}
	return ParseClipJSON(raw, id, u.String())
}

type espnResp struct {
	Videos []struct {
		ID          int    `json:"id"`
		Headline    string `json:"headline"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Thumbnail   string `json:"thumbnail"`
		Links       struct {
			Source struct {
				HLS struct {
					Href string `json:"href"`
				} `json:"HLS"`
				HD struct {
					Href string `json:"href"`
				} `json:"HD"`
				Full struct {
					Href string `json:"href"`
				} `json:"full"`
			} `json:"source"`
		} `json:"links"`
	} `json:"videos"`
}

// ParseClipJSON разбирает ответ api-app.espn.com/v1/video/clips/<id>.
func ParseClipJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r espnResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON ESPN: %w", err)
	}
	if len(r.Videos) == 0 {
		return nil, fmt.Errorf("клип ESPN %s не найден", fallbackID)
	}
	v := r.Videos[0]
	id := fallbackID
	if v.ID > 0 {
		id = fmt.Sprintf("%d", v.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Headline,
		Description: v.Description,
		Duration:    float64(v.Duration),
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "espn",
	}
	if v.Links.Source.HLS.Href != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.Links.Source.HLS.Href,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.Links.Source.HD.Href != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-hd",
			URL:      v.Links.Source.HD.Href,
			Ext:      "mp4",
			Protocol: "https",
			Height:   720,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.Links.Source.Full.Href != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-full",
			URL:      v.Links.Source.Full.Href,
			Ext:      "mp4",
			Protocol: "https",
			Height:   480,
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ESPN %s не найдены", id)
	}
	return info, nil
}
