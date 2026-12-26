// Поиск YouTube (ytsearch: / ytsearchN:), 1-to-1 аналог yt_dlp/extractor/youtube/_search.py.
package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/extractor/youtube/innertube"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

var reSearchSpec = regexp.MustCompile(`(?i)^ytsearch(\d+|all)?:(.+)$`)

// ParseSearchSpec разбирает префикс вида "ytsearch5:golang tutorial" или "ytsearch:lofi".
// Возвращает query, максимальное число результатов (0 = all) и флаг совпадения.
func ParseSearchSpec(raw string) (query string, limit int, ok bool) {
	m := reSearchSpec.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return "", 0, false
	}
	query = strings.TrimSpace(m[2])
	if query == "" {
		return "", 0, false
	}
	switch strings.ToLower(m[1]) {
	case "":
		return query, 1, true
	case "all":
		return query, 0, true
	default:
		n, err := strconv.Atoi(m[1])
		if err != nil || n < 1 {
			n = 1
		}
		return query, n, true
	}
}

// ExtractSearch выполняет поиск через InnerTube /youtubei/v1/search и возвращает VideoInfo с Entries.
func (e *Extractor) ExtractSearch(ctx context.Context, rawSpec string, opts *extractor.Options) (*model.VideoInfo, error) {
	query, limit, ok := ParseSearchSpec(rawSpec)
	if !ok {
		return nil, fmt.Errorf("некорректный поисковый запрос YouTube: %q", rawSpec)
	}
	if opts == nil {
		opts = &extractor.Options{Client: utils.NewClient()}
	}
	data, err := innertube.Search(innertubeFetcher{opts.Client}, query, innertube.Web)
	if err != nil {
		return nil, fmt.Errorf("поиск YouTube %q: %w", query, err)
	}
	entries := ParseSearchResults(data, limit)
	if len(entries) == 0 {
		return nil, fmt.Errorf("по запросу %q ничего не найдено", query)
	}
	return &model.VideoInfo{
		ID:            "ytsearch:" + query,
		Title:         query,
		Playlist:      query,
		PlaylistID:    "ytsearch:" + query,
		PlaylistCount: len(entries),
		Extractor:     "youtube:search",
		Entries:       entries,
	}, nil
}

// ParseSearchResults рекурсивно извлекает videoRenderer из JSON-ответа /youtubei/v1/search.
func ParseSearchResults(data []byte, limit int) []*model.VideoInfo {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []*model.VideoInfo
	var walk func(node any)
	walk = func(node any) {
		if limit > 0 && len(out) >= limit {
			return
		}
		switch v := node.(type) {
		case map[string]any:
			if vr, ok := v["videoRenderer"].(map[string]any); ok {
				id, _ := vr["videoId"].(string)
				if id != "" && !seen[id] {
					seen[id] = true
					title := extractRunsText(vr["title"])
					uploader := extractRunsText(vr["ownerText"])
					durText := extractRunsText(vr["lengthText"])
					out = append(out, &model.VideoInfo{
						ID:            id,
						Title:         title,
						Uploader:      uploader,
						Duration:      parseClockDuration(durText),
						URL:           "https://www.youtube.com/watch?v=" + id,
						WebpageURL:    "https://www.youtube.com/watch?v=" + id,
						Extractor:     "youtube",
						PlaylistIndex: len(out) + 1,
					})
					if limit > 0 && len(out) >= limit {
						return
					}
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, item := range v {
				walk(item)
			}
		}
	}
	walk(root)
	return out
}

func extractRunsText(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	if s, ok := m["simpleText"].(string); ok && s != "" {
		return s
	}
	if runs, ok := m["runs"].([]any); ok {
		var sb strings.Builder
		for _, r := range runs {
			if rm, ok := r.(map[string]any); ok {
				if t, ok := rm["text"].(string); ok {
					sb.WriteString(t)
				}
			}
		}
		return sb.String()
	}
	return ""
}

func parseClockDuration(s string) float64 {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	var total float64
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return 0
		}
		total = total*60 + float64(n)
	}
	return total
}
