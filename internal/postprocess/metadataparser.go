// Парсер и модификатор метаданных (--parse-metadata "FROM:TO"),
// 1-to-1 аналог yt_dlp/postprocessor/metadataparser.py.
package postprocess

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/model"
)

// MetadataRule описывает одно правило извлечения метаданных "FROM:REGEX".
// Например: "title:(?P<uploader>.+?) - (?P<title>.+)"
type MetadataRule struct {
	FromField string
	Pattern   *regexp.Regexp
}

// ParseMetadataRule компилирует строку формата "FROM:REGEX" (с поддержкой синтаксиса (?P<name>...) из yt-dlp).
func ParseMetadataRule(spec string) (*MetadataRule, error) {
	idx := strings.IndexByte(spec, ':')
	if idx <= 0 || idx >= len(spec)-1 {
		return nil, fmt.Errorf("некорректное правило --parse-metadata %q (ожидалось FIELD:REGEX)", spec)
	}
	field := strings.TrimSpace(spec[:idx])
	rawRe := spec[idx+1:]
	// В Go regexp уже поддерживает (?P<name>...), приводим простой синтаксис %(field)s -> (?P<field>.+).
	re, err := regexp.Compile(convertTemplateToRegex(rawRe))
	if err != nil {
		return nil, fmt.Errorf("ошибка регулярного выражения в --parse-metadata %q: %w", spec, err)
	}
	return &MetadataRule{FromField: field, Pattern: re}, nil
}

// MetadataParserPP применяет набор правил MetadataRule к model.VideoInfo.
type MetadataParserPP struct {
	Rules []*MetadataRule
}

// NewMetadataParserPP создаёт постобработчик из списка строковых спецификаций.
func NewMetadataParserPP(specs []string) (*MetadataParserPP, error) {
	rules := make([]*MetadataRule, 0, len(specs))
	for _, s := range specs {
		r, err := ParseMetadataRule(s)
		if err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return &MetadataParserPP{Rules: rules}, nil
}

// Name возвращает имя постобработчика.
func (m *MetadataParserPP) Name() string { return "MetadataParser" }

// Apply применяет все правила к info на месте.
func (m *MetadataParserPP) Apply(info *model.VideoInfo) {
	if info == nil {
		return
	}
	for _, rule := range m.Rules {
		src := getInfoField(info, rule.FromField)
		if src == "" {
			continue
		}
		match := rule.Pattern.FindStringSubmatch(src)
		if match == nil {
			continue
		}
		names := rule.Pattern.SubexpNames()
		for i, name := range names {
			if i == 0 || name == "" || i >= len(match) {
				continue
			}
			setInfoField(info, name, strings.TrimSpace(match[i]))
		}
	}
}

// Run реализует PostProcessor.
func (m *MetadataParserPP) Run(_ context.Context, filePath string, info *model.VideoInfo) (string, []string, error) {
	m.Apply(info)
	return filePath, nil, nil
}

var templateFieldRe = regexp.MustCompile(`%\(([a-zA-Z0-9_]+)\)s`)

func convertTemplateToRegex(raw string) string {
	if !strings.Contains(raw, "%(") {
		return raw
	}
	// Экранируем только если это шаблон вида "%(artist)s - %(title)s", а не готовый regex.
	var b strings.Builder
	last := 0
	for _, loc := range templateFieldRe.FindAllStringSubmatchIndex(raw, -1) {
		b.WriteString(regexp.QuoteMeta(raw[last:loc[0]]))
		field := raw[loc[2]:loc[3]]
		b.WriteString("(?P<")
		b.WriteString(field)
		b.WriteString(">.+) ")
		// убираем лишний пробел:
		s := b.String()
		b.Reset()
		b.WriteString(strings.TrimSuffix(s, " "))
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(raw[last:]))
	return "^" + b.String() + "$"
}

func getInfoField(info *model.VideoInfo, name string) string {
	switch strings.ToLower(name) {
	case "title":
		return info.Title
	case "uploader", "artist", "creator":
		return info.Uploader
	case "uploader_id":
		return info.UploaderID
	case "upload_date":
		return info.UploadDate
	case "description":
		return info.Description
	case "id":
		return info.ID
	case "playlist":
		return info.Playlist
	default:
		if info.AdditionalData != nil {
			if v, ok := info.AdditionalData[name]; ok {
				return fmt.Sprint(v)
			}
		}
		return ""
	}
}

func setInfoField(info *model.VideoInfo, name, val string) {
	switch strings.ToLower(name) {
	case "title":
		info.Title = val
	case "uploader", "artist", "creator":
		info.Uploader = val
	case "uploader_id":
		info.UploaderID = val
	case "upload_date":
		info.UploadDate = val
	case "description":
		info.Description = val
	default:
		if info.AdditionalData == nil {
			info.AdditionalData = map[string]any{}
		}
		info.AdditionalData[name] = val
	}
}
