// Package academicearth — экстрактор AcademicEarth academicearth.org (1-to-1 аналог yt_dlp/extractor/academicearth.py).
package academicearth

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "academicearth" }

func (e *Extractor) Domains() []string {
	return []string{"academicearth.org", "www.academicearth.org"}
}

var reAECourse = regexp.MustCompile(`/playlists/([^/?#]+)`)
var reAETitle = regexp.MustCompile(`<h1[^>]*>([^<]+)</h1>`)
var reAEVideo = regexp.MustCompile(`https?://(?:www\.)?(?:youtube\.com/embed/|youtu\.be/)([A-Za-z0-9_-]{11})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAECourse.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAECourse.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID AcademicEarth из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка AcademicEarth: %w", err)
	}
	return ParsePlaylistHTML(string(page), id, u.String())
}

// ParsePlaylistHTML извлекает список лекций курса AcademicEarth.
func ParsePlaylistHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	title := id
	if tm := reAETitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	matches := reAEVideo.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("лекции AcademicEarth %s не найдены", id)
	}
	info := &model.VideoInfo{
		ID:            id,
		Title:         title,
		Playlist:      title,
		PlaylistID:    id,
		Uploader:      "AcademicEarth",
		URL:           pageURL,
		WebpageURL:    pageURL,
		Extractor:     "academicearth",
		PlaylistCount: len(matches),
	}
	for i, m := range matches {
		vid := m[1]
		entryURL := "https://www.youtube.com/watch?v=" + vid
		info.Entries = append(info.Entries, &model.VideoInfo{
			ID:            vid,
			Title:         fmt.Sprintf("%s — Lecture %d", title, i+1),
			URL:           entryURL,
			WebpageURL:    entryURL,
			Extractor:     "youtube",
			PlaylistIndex: i + 1,
		})
	}
	return info, nil
}
