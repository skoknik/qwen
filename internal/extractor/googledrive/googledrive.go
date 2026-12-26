// Package googledrive — экстрактор Google Drive (1-to-1 аналог yt_dlp/extractor/googledrive.py).
package googledrive

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "googledrive" }

func (e *Extractor) Domains() []string {
	return []string{"drive.google.com", "docs.google.com"}
}

var reFileID = regexp.MustCompile(`(?:/file/d/|/uc\?.*id=|/open\?.*id=)([A-Za-z0-9_-]{10,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFileID.MatchString(u.String()) || u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		if m := reFileID.FindStringSubmatch(u.String()); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID файла Google Drive из %s", u)
	}

	infoURL := "https://drive.google.com/get_video_info?docid=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, infoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Google Drive get_video_info: %w", err)
	}
	return ParseVideoInfo(string(raw), id)
}

// ParseVideoInfo разбирает urlencoded ответ get_video_info Google Drive.
func ParseVideoInfo(raw, id string) (*model.VideoInfo, error) {
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return nil, fmt.Errorf("разбор get_video_info: %w", err)
	}
	title := vals.Get("title")
	if title == "" {
		title = "Google Drive " + id
	}
	dur, _ := strconv.ParseFloat(vals.Get("length_seconds"), 64)

	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   dur,
		URL:        "https://drive.google.com/file/d/" + id + "/view",
		WebpageURL: "https://drive.google.com/file/d/" + id + "/view",
		Extractor:  "googledrive",
	}

	// Прямая ссылка на исходный файл (source)
	sourceURL := "https://drive.usercontent.google.com/download?id=" + url.QueryEscape(id) + "&export=download&confirm=t"
	info.Formats = append(info.Formats, model.Format{
		ID:       "source",
		URL:      sourceURL,
		Ext:      "mp4",
		Protocol: "https",
		HasVideo: true,
		HasAudio: true,
		Quality:  12000,
		Label:    "source original",
	})

	// Перекодированные форматы из fmt_stream_map (itag|url,itag|url)
	for _, entry := range strings.Split(vals.Get("fmt_stream_map"), ",") {
		parts := strings.SplitN(entry, "|", 2)
		if len(parts) != 2 || parts[1] == "" {
			continue
		}
		h := itagHeight(parts[0])
		info.Formats = append(info.Formats, model.Format{
			ID:       parts[0],
			URL:      parts[1],
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
			Label:    fmt.Sprintf("%dp", h),
		})
	}
	return info, nil
}

func itagHeight(itag string) int {
	switch itag {
	case "18":
		return 360
	case "59":
		return 480
	case "22":
		return 720
	case "37":
		return 1080
	default:
		return 0
	}
}
