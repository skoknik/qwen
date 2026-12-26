// Package archiveorg — экстрактор Internet Archive (1-to-1 аналог yt_dlp/extractor/archiveorg.py).
package archiveorg

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "archiveorg" }

func (e *Extractor) Domains() []string {
	return []string{"archive.org"}
}

var reItemID = regexp.MustCompile(`^/(?:details|embed)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reItemID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reItemID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID archive.org из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, "https://archive.org/metadata/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("archive.org metadata API: %w", err)
	}
	return ParseMetadata(raw, id)
}

type archiveResp struct {
	Server   string `json:"server"`
	Dir      string `json:"dir"`
	Metadata struct {
		Identifier  string `json:"identifier"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Creator     string `json:"creator"`
		Date        string `json:"date"`
	} `json:"metadata"`
	Files []struct {
		Name   string `json:"name"`
		Format string `json:"format"`
		Size   string `json:"size"`
		Length string `json:"length"`
		Height string `json:"height"`
		Width  string `json:"width"`
	} `json:"files"`
}

// ParseMetadata разбирает JSON ответа archive.org/metadata/{id}.
func ParseMetadata(data []byte, fallbackID string) (*model.VideoInfo, error) {
	var ar archiveResp
	if err := json.Unmarshal(data, &ar); err != nil {
		return nil, fmt.Errorf("разбор JSON archive.org: %w", err)
	}
	id := ar.Metadata.Identifier
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ar.Metadata.Title,
		Description: ar.Metadata.Description,
		Uploader:    ar.Metadata.Creator,
		UploadDate:  strings.ReplaceAll(ar.Metadata.Date, "-", ""),
		URL:         "https://archive.org/details/" + id,
		WebpageURL:  "https://archive.org/details/" + id,
		Extractor:   "archiveorg",
	}

	mediaExts := map[string]bool{
		"mp4": true, "webm": true, "mkv": true, "ogv": true,
		"mp3": true, "ogg": true, "flac": true, "wav": true, "m4a": true,
	}

	for i, f := range ar.Files {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(f.Name)), ".")
		if !mediaExts[ext] {
			continue
		}
		fileURL := fmt.Sprintf("https://archive.org/download/%s/%s", id, url.PathEscape(f.Name))
		size, _ := strconv.ParseInt(f.Size, 10, 64)
		w, _ := strconv.Atoi(f.Width)
		h, _ := strconv.Atoi(f.Height)
		if info.Duration == 0 && f.Length != "" {
			if dur, err := strconv.ParseFloat(f.Length, 64); err == nil {
				info.Duration = dur
			}
		}
		isAudio := ext == "mp3" || ext == "ogg" || ext == "flac" || ext == "wav" || ext == "m4a"
		q := 10000 + h
		if isAudio {
			q = 200
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("%s-%d", ext, i),
			URL:      fileURL,
			Ext:      ext,
			Protocol: "https",
			Width:    w,
			Height:   h,
			Filesize: size,
			HasVideo: !isAudio,
			HasAudio: true,
			Quality:  q,
			Label:    f.Format,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиафайлы в архиве %s не найдены", id)
	}
	return info, nil
}
