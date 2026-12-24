// Package generic — экстрактор произвольных страниц: ищет <video src>,
// og:video, прямые ссылки на медиа в HTML. Аналог GenericIE (урезанный).
package generic

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

type Extractor struct{}

func (e *Extractor) Name() string         { return "generic" }
func (e *Extractor) Domains() []string    { return nil } // спец-режим, матчится вне доменов
func (e *Extractor) Accept(*url.URL) bool { return false }

var (
	reVideoSrc = regexp.MustCompile(`(?i)<video[^>]+src=["']([^"']+)["']`)
	reOgVideo  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:video(?:_secure)?["'][^>]+content=["']([^"']+)["']`)
	reTitle    = regexp.MustCompile(`(?i)<title[^>]*>([^<]+)</title>`)
	mediaExts  = []string{".mp4", ".webm", ".mkv", ".m4a", ".mp3", ".ogg", ".opus", ".mov"}
)

// Extract реализует интерфейс extractor.Extractor (обычный путь не используется —
// generic вызывается напрямую из cli как fallback).
func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	return e.ExtractAny(ctx, u.String(), opts)
}

// ExtractAny скачивает произвольную HTML-страницу и ищет в ней медиа.
func (e *Extractor) ExtractAny(ctx context.Context, webpage string, opts *extractor.Options) (*model.VideoInfo, error) {
	htmlBytes, err := opts.Client.Get(webpage, nil)
	if err != nil {
		return nil, err
	}
	html := string(htmlBytes)

	base, _ := url.Parse(webpage)
	var mediaURL string
	for _, re := range []*regexp.Regexp{reOgVideo, reVideoSrc} {
		if m := re.FindStringSubmatch(html); m != nil {
			mediaURL = m[1]
			break
		}
	}
	if mediaURL == "" {
		return nil, fmt.Errorf("медиа не найдено на странице (нет <video> или og:video)")
	}
	ref, err := url.Parse(mediaURL)
	if err != nil {
		return nil, err
	}
	abs := base.ResolveReference(ref)
	ext := strings.ToLower(url.QueryEscape(""))
	p := strings.ToLower(abs.Path)
	for _, me := range mediaExts {
		if strings.HasSuffix(p, me) {
			ext = me
			break
		}
	}
	if ext == "" {
		ext = ".mp4"
	}

	title := abs.Host
	if m := reTitle.FindStringSubmatch(html); m != nil {
		title = strings.TrimSpace(m[1])
	}

	return &model.VideoInfo{
		ID:        abs.String(),
		Title:     title,
		URL:       webpage,
		Extractor: "generic",
		Formats: []model.Format{{
			ID: "direct", URL: abs.String(), Ext: strings.TrimPrefix(ext, "."),
			Protocol: abs.Scheme, HasVideo: true, HasAudio: true,
			Quality: 10000, Label: "embedded media",
		}},
	}, nil
}
