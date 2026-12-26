// Package zdf — экстрактор ZDF Mediathek zdf.de (1-to-1 аналог yt_dlp/extractor/zdf.py).
package zdf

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

func (e *Extractor) Name() string { return "zdf" }

func (e *Extractor) Domains() []string {
	return []string{"zdf.de", "3sat.de"}
}

var (
	reZDFPath  = regexp.MustCompile(`\.html$|/video/`)
	reAPIToken = regexp.MustCompile(`"apiToken"\s*:\s*"([^"]+)"`)
	reContent  = regexp.MustCompile(`"content"\s*:\s*"(https://api\.zdf\.de/content/documents/[^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZDFPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы zdf.de: %w", err)
	}
	tokMatch := reAPIToken.FindSubmatch(page)
	contentMatch := reContent.FindSubmatch(page)
	if tokMatch == nil || contentMatch == nil {
		return nil, fmt.Errorf("не найдены apiToken/content URL ZDF на %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, string(contentMatch[1]), map[string]string{
		"Api-Auth": "Bearer " + string(tokMatch[1]),
	})
	if err != nil {
		return nil, fmt.Errorf("ZDF Content API: %w", err)
	}
	return ParsePTMD(raw, u.String())
}

type zdfPTMD struct {
	Basename     string `json:"basename"`
	Title        string `json:"title"`
	PriorityList []struct {
		Formitaeten []struct {
			Type      string `json:"type"`
			Qualities []struct {
				Quality string `json:"quality"`
				Audio   struct {
					Tracks []struct {
						URI      string `json:"uri"`
						Language string `json:"language"`
					} `json:"tracks"`
				} `json:"audio"`
			} `json:"qualities"`
		} `json:"formitaeten"`
	} `json:"priorityList"`
}

// ParsePTMD разбирает JSON-ответ PTMD плеера ZDF.
func ParsePTMD(data []byte, pageURL string) (*model.VideoInfo, error) {
	var doc zdfPTMD
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор JSON ZDF: %w", err)
	}
	id := doc.Basename
	if id == "" {
		id = "zdf"
	}
	title := doc.Title
	if title == "" {
		title = id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zdf",
	}
	for _, pl := range doc.PriorityList {
		for _, f := range pl.Formitaeten {
			for _, q := range f.Qualities {
				for _, tr := range q.Audio.Tracks {
					if tr.URI == "" {
						continue
					}
					proto := "https"
					if strings.Contains(tr.URI, ".m3u8") || strings.Contains(f.Type, "m3u8") {
						proto = "m3u8"
					}
					h := 720
					if q.Quality == "hd" || q.Quality == "veryhigh" {
						h = 1080
					} else if q.Quality == "low" {
						h = 360
					}
					info.Formats = append(info.Formats, model.Format{
						ID:       fmt.Sprintf("zdf-%s-%s", q.Quality, tr.Language),
						URL:      tr.URI,
						Ext:      "mp4",
						Protocol: proto,
						Height:   h,
						HasVideo: true,
						HasAudio: true,
						Quality:  10000 + h,
						Label:    q.Quality,
					})
				}
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ZDF %s не найдены", id)
	}
	return info, nil
}
