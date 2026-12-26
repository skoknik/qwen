// Package dropbox — экстрактор Dropbox (1-to-1 аналог yt_dlp/extractor/dropbox.py).
package dropbox

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "dropbox" }

func (e *Extractor) Domains() []string {
	return []string{"dropbox.com", "dl.dropboxusercontent.com"}
}

var reShareID = regexp.MustCompile(`^/(?:s|sh|scl/fi)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShareID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reShareID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректная ссылка Dropbox: %s", u)
	}
	return BuildDirectInfo(u, m[1]), nil
}

// BuildDirectInfo преобразует публичную ссылку Dropbox в прямую ссылку скачивания (?dl=1).
func BuildDirectInfo(u *url.URL, id string) *model.VideoInfo {
	dlURL := *u
	q := dlURL.Query()
	q.Set("dl", "1")
	dlURL.RawQuery = q.Encode()

	base := filepath.Base(strings.TrimRight(u.Path, "/"))
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(base)), ".")
	title := strings.TrimSuffix(base, filepath.Ext(base))
	if ext == "" {
		ext = "mp4"
	}
	if title == "" || title == id {
		title = "Dropbox " + id
	}
	isAudio := ext == "mp3" || ext == "wav" || ext == "flac" || ext == "m4a" || ext == "ogg"

	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        u.String(),
		WebpageURL: u.String(),
		Extractor:  "dropbox",
		Formats: []model.Format{{
			ID:       "source",
			URL:      dlURL.String(),
			Ext:      ext,
			Protocol: "https",
			HasVideo: !isAudio,
			HasAudio: true,
			Quality:  11000,
			Label:    "original",
		}},
	}
}
