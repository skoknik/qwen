// Package applepodcasts — экстрактор Apple Podcasts podcasts.apple.com (1-to-1 аналог yt_dlp/extractor/applepodcasts.py).
package applepodcasts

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

func (e *Extractor) Name() string { return "applepodcasts" }

func (e *Extractor) Domains() []string {
	return []string{"podcasts.apple.com"}
}

var (
	reApplePodID = regexp.MustCompile(`/podcast/[^/]+/id(\d+)`)
	reLDJSON     = regexp.MustCompile(`(?s)<script[^>]+type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	reAssetURL   = regexp.MustCompile(`"assetUrl"\s*:\s*"(https?://[^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reApplePodID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	epID := u.Query().Get("i")
	if epID == "" {
		if m := reApplePodID.FindStringSubmatch(u.Path); m != nil {
			epID = m[1]
		}
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Apple Podcasts: %w", err)
	}
	return ParsePage(page, epID, u.String())
}

type applePodLD struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	AssociatedMedia struct {
		ContentURL string `json:"contentUrl"`
	} `json:"associatedMedia"`
}

// ParsePage извлекает аудио-выпуск из JSON-LD / shoebox данных Apple Podcasts.
func ParsePage(page []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Apple Podcast " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "applepodcasts",
	}
	for _, m := range reLDJSON.FindAllSubmatch(page, 5) {
		var ld applePodLD
		if json.Unmarshal(m[1], &ld) == nil {
			if ld.Name != "" {
				info.Title = ld.Name
			}
			if ld.Description != "" {
				info.Description = ld.Description
			}
			if ld.AssociatedMedia.ContentURL != "" {
				info.Formats = append(info.Formats, buildAudioFormat("ld-audio", ld.AssociatedMedia.ContentURL))
			}
		}
	}
	if len(info.Formats) == 0 {
		if m := reAssetURL.FindSubmatch(page); m != nil {
			info.Formats = append(info.Formats, buildAudioFormat("asset-audio", string(m[1])))
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудио-поток Apple Podcasts %s не найден", id)
	}
	return info, nil
}

func buildAudioFormat(fid, link string) model.Format {
	ext := "mp3"
	if strings.Contains(link, ".m4a") {
		ext = "m4a"
	} else if strings.Contains(link, ".aac") {
		ext = "aac"
	}
	return model.Format{
		ID:       fid,
		URL:      link,
		Ext:      ext,
		Protocol: "https",
		HasVideo: false,
		HasAudio: true,
		Quality:  500,
	}
}
