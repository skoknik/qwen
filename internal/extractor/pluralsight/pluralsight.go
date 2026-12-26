// Package pluralsight — экстрактор Pluralsight pluralsight.com (1-to-1 аналог yt_dlp/extractor/pluralsight.py).
package pluralsight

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

func (e *Extractor) Name() string { return "pluralsight" }

func (e *Extractor) Domains() []string {
	return []string{"pluralsight.com", "www.pluralsight.com", "app.pluralsight.com"}
}

var rePluralsightPath = regexp.MustCompile(`/(?:player|library/courses/[^/]+|course-player)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePluralsightPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	clipID := u.Query().Get("clip")
	course := u.Query().Get("course")
	if clipID == "" {
		clipID = course
	}
	if clipID == "" {
		clipID = u.Path
	}
	apiURL := "https://app.pluralsight.com/video/clips/v3/viewclip"
	raw, err := opts.Client.GetContext(ctx, apiURL+"?clipId="+url.QueryEscape(clipID), nil)
	if err != nil {
		return nil, fmt.Errorf("Pluralsight API: %w", err)
	}
	return ParseViewClipJSON(raw, clipID, u.String())
}

type psViewClip struct {
	Title string `json:"title"`
	URLs  []struct {
		URL     string `json:"url"`
		CDN     string `json:"cdn"`
		Rank    int    `json:"rank"`
		Quality string `json:"quality"`
	} `json:"urls"`
}

// ParseViewClipJSON разбирает JSON ответа viewclip Pluralsight.
func ParseViewClipJSON(data []byte, clipID, pageURL string) (*model.VideoInfo, error) {
	var vc psViewClip
	if err := json.Unmarshal(data, &vc); err != nil {
		return nil, fmt.Errorf("разбор JSON Pluralsight: %w", err)
	}
	title := vc.Title
	if title == "" {
		title = "Pluralsight " + clipID
	}
	info := &model.VideoInfo{
		ID:         clipID,
		Title:      title,
		Uploader:   "Pluralsight",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pluralsight",
	}
	for i, u := range vc.URLs {
		if u.URL == "" {
			continue
		}
		fid := u.CDN
		if fid == "" {
			fid = fmt.Sprintf("ps-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			Label:    u.Quality,
			URL:      u.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Pluralsight %s не найдены", clipID)
	}
	return info, nil
}
