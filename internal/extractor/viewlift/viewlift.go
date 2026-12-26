// Package viewlift — экстрактор ViewLift OTT (SnagFilms, Monumental, Hoichoi и др.) (1-to-1 аналог yt_dlp/extractor/viewlift.py).
package viewlift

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

func (e *Extractor) Name() string { return "viewlift" }

func (e *Extractor) Domains() []string {
	return []string{"viewlift.com", "www.viewlift.com", "snagfilms.com", "hoichoi.tv", "monumentalsportsnetwork.com"}
}

var reViewLiftID = regexp.MustCompile(`/(?:films|videos|embed)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reViewLiftID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reViewLiftID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ViewLift из %s", u)
	}
	apiURL := "https://prod-api.viewlift.com/entitlement/video/status?id=" + url.QueryEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ViewLift API: %w", err)
	}
	return ParseVideoStatusJSON(raw, m[1], u.String())
}

type viewLiftResp struct {
	Video struct {
		Gist struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Runtime     float64 `json:"runtime"`
			PosterURL   string  `json:"posterImageUrl"`
		} `json:"gist"`
		StreamingInfo struct {
			VideoAssets struct {
				HLS  string `json:"hls"`
				MPEG []struct {
					URL     string `json:"url"`
					Rendition string `json:"renditionValue"`
				} `json:"mpeg"`
			} `json:"videoAssets"`
		} `json:"streamingInfo"`
	} `json:"video"`
}

// ParseVideoStatusJSON разбирает JSON ViewLift entitlement API.
func ParseVideoStatusJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp viewLiftResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON ViewLift: %w", err)
	}
	g := resp.Video.Gist
	id := g.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       g.Title,
		Description: g.Description,
		Duration:    g.Runtime,
		Thumbnail:   g.PosterURL,
		Uploader:    "ViewLift",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "viewlift",
	}
	assets := resp.Video.StreamingInfo.VideoAssets
	if assets.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: assets.HLS, ManifestURL: assets.HLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	for i, mp := range assets.MPEG {
		if mp.URL == "" {
			continue
		}
		fid := mp.Rendition
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: mp.URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ViewLift %s не найдены", id)
	}
	return info, nil
}
