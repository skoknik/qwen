// Package svt — экстрактор SVT Play svtplay.se (1-to-1 аналог yt_dlp/extractor/svt.py).
package svt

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

func (e *Extractor) Name() string { return "svt" }

func (e *Extractor) Domains() []string {
	return []string{"svtplay.se", "svt.se"}
}

var reSVTPlay = regexp.MustCompile(`/video/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSVTPlay.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSVTPlay.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID SVT Play из %s", u)
	}
	id := m[1]
	apiURL := "https://api.svt.se/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SVT Video API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type svtVideo struct {
	ProgramTitle    string `json:"programTitle"`
	EpisodeTitle    string `json:"episodeTitle"`
	ContentDuration int    `json:"contentDuration"`
	VideoReferences []struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	} `json:"videoReferences"`
	SubtitleReferences []struct {
		URL    string `json:"url"`
		Format string `json:"format"`
		Lang   string `json:"language"`
	} `json:"subtitleReferences"`
}

// ParseVideoJSON разбирает JSON-ответ api.svt.se/video/<id>.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v svtVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON SVT: %w", err)
	}
	title := strings.TrimSpace(v.ProgramTitle)
	if v.EpisodeTitle != "" {
		if title != "" {
			title += " - " + v.EpisodeTitle
		} else {
			title = v.EpisodeTitle
		}
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   float64(v.ContentDuration),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "svt",
	}
	for i, r := range v.VideoReferences {
		if r.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(r.Format, "hls") || strings.Contains(r.URL, ".m3u8") {
			proto = "m3u8"
		} else if strings.Contains(r.Format, "dash") || strings.Contains(r.URL, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("svt-%d-%s", i, r.Format),
			URL:      r.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
			Label:    r.Format,
		})
	}
	for _, s := range v.SubtitleReferences {
		if s.URL == "" {
			continue
		}
		lang := s.Lang
		if lang == "" {
			lang = "sv"
		}
		info.Subtitles = append(info.Subtitles, model.Subtitle{
			Lang: lang,
			URL:  s.URL,
			Ext:  "vtt",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SVT %s не найдены", id)
	}
	return info, nil
}
