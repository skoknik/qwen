package utils

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
)

// DefaultOutputTemplate — шаблон выходного имени по умолчанию (как в yt-dlp).
const DefaultOutputTemplate = "%(title)s [%(id)s].%(ext)s"

var reTemplateToken = regexp.MustCompile(`%\(([^)|]+)(?:\|([^)]*))?\)([0-9]*[ds])`)

// RenderTemplate форматирует выходной путь по yt-dlp-совместимому шаблону -o.
// Поддерживает поля: title, id, ext, uploader, uploader_id, upload_date,
// extractor, playlist, playlist_id, playlist_index, format_id, height, width,
// resolution, vcodec, acodec, а также fallback %(field|NA)s и ширину %02d.
func RenderTemplate(tmpl string, info *model.VideoInfo, f *model.Format, overrideExt string) string {
	if strings.TrimSpace(tmpl) == "" {
		tmpl = DefaultOutputTemplate
	}
	ext := overrideExt
	if ext == "" && f != nil {
		ext = f.Ext
	}
	if ext == "" {
		ext = "mp4"
	}

	out := reTemplateToken.ReplaceAllStringFunc(tmpl, func(tok string) string {
		m := reTemplateToken.FindStringSubmatch(tok)
		if len(m) < 4 {
			return tok
		}
		field, fallback, verb := m[1], m[2], m[3]
		if fallback == "" {
			fallback = "NA"
		}
		val, ok := lookupTemplateField(field, info, f, ext)
		if !ok || val == "" {
			if strings.HasSuffix(verb, "d") {
				return fallback
			}
			return SanitizeFileName(fallback)
		}
		if strings.HasSuffix(verb, "d") {
			if n, err := strconv.Atoi(val); err == nil {
				return fmt.Sprintf("%"+verb, n)
			}
		}
		if field == "ext" {
			return val
		}
		return SanitizeFileName(val)
	})

	if filepath.Ext(out) == "" && ext != "" {
		out += "." + ext
	}
	return out
}

func lookupTemplateField(field string, info *model.VideoInfo, f *model.Format, ext string) (string, bool) {
	if info == nil {
		info = &model.VideoInfo{}
	}
	switch field {
	case "title":
		return info.Title, info.Title != ""
	case "id":
		return info.ID, info.ID != ""
	case "ext":
		return ext, ext != ""
	case "uploader":
		return info.Uploader, info.Uploader != ""
	case "uploader_id":
		return info.UploaderID, info.UploaderID != ""
	case "upload_date":
		return info.UploadDate, info.UploadDate != ""
	case "extractor":
		return info.Extractor, info.Extractor != ""
	case "playlist":
		return info.Playlist, info.Playlist != ""
	case "playlist_id":
		return info.PlaylistID, info.PlaylistID != ""
	case "playlist_index":
		if info.PlaylistIndex > 0 {
			return strconv.Itoa(info.PlaylistIndex), true
		}
		return "", false
	case "duration":
		if info.Duration > 0 {
			return strconv.Itoa(int(info.Duration)), true
		}
		return "", false
	}
	if f != nil {
		switch field {
		case "format_id":
			return f.ID, f.ID != ""
		case "height":
			if f.Height > 0 {
				return strconv.Itoa(f.Height), true
			}
		case "width":
			if f.Width > 0 {
				return strconv.Itoa(f.Width), true
			}
		case "resolution":
			return f.Resolution(), true
		case "vcodec":
			return f.VCodec, f.VCodec != ""
		case "acodec":
			return f.ACodec, f.ACodec != ""
		}
	}
	return "", false
}

// SanitizeFileName очищает имя файла от запрещённых символов ОС.
func SanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		"\\", "_", "/", "_", ":", "_", "*", "_",
		"?", "_", "\"", "_", "<", "_", ">", "_",
		"|", "_", "\n", " ", "\r", " ",
	)
	name = strings.TrimSpace(replacer.Replace(name))
	if len(name) > 200 {
		name = name[:200]
	}
	if name == "" {
		name = "video"
	}
	return name
}
