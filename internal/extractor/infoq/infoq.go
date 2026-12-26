// Package infoq — экстрактор InfoQ infoq.com/presentations (1-to-1 аналог yt_dlp/extractor/infoq.py).
package infoq

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "infoq" }

func (e *Extractor) Domains() []string {
	return []string{"infoq.com", "www.infoq.com"}
}

var reInfoQPath = regexp.MustCompile(`/presentations/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reInfoQPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reInfoQPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug InfoQ из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("InfoQ webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reInfoQP        = regexp.MustCompile(`P\.s\s*=\s*['"]([^'"]+)['"]`)
	reInfoQAudioMP3 = regexp.MustCompile(`name=["']filename["'][^>]+value=["']([^"']+\.mp3)["']`)
	reInfoQHLS      = regexp.MustCompile(`https?://[^"'\\]+\.m3u8[^"'\\]*`)
)

// ParseWebpage извлекает HLS/MP4/MP3 потоки презентации InfoQ (включая base64 P.s).
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "infoq",
	}
	if m := reInfoQP.FindStringSubmatch(htmlDoc); m != nil {
		streamURL := m[1]
		if !strings.HasPrefix(streamURL, "http") {
			if dec, err := base64.StdEncoding.DecodeString(streamURL); err == nil && strings.HasPrefix(string(dec), "http") {
				streamURL = string(dec)
			}
		}
		if strings.HasPrefix(streamURL, "http") {
			proto := "https"
			if strings.Contains(streamURL, ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       "infoq-video",
				URL:      streamURL,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		if m3u8 := reInfoQHLS.FindString(htmlDoc); m3u8 != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "infoq-hls",
				URL:      m3u8,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if m := reInfoQAudioMP3.FindStringSubmatch(htmlDoc); m != nil {
		audioURL := m[1]
		if !strings.HasPrefix(audioURL, "http") {
			audioURL = "https://res.infoq.com/presentations/" + strings.TrimPrefix(audioURL, "/")
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "infoq-mp3",
			URL:      audioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки InfoQ %s не найдены", id)
	}
	return info, nil
}
