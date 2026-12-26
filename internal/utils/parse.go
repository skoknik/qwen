package utils

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ExtractJSONObject находит в тексте объект вида `varName = {...};`
// и возвращает его JSON-подстроку. Учитывает вложенные скобки и строки.
// Аналог _search_json из yt-dlp.
func ExtractJSONObject(html, varName string) ([]byte, error) {
	idx := strings.Index(html, varName)
	if idx < 0 {
		return nil, fmt.Errorf("переменная %q не найдена в HTML", varName)
	}
	start := strings.IndexByte(html[idx:], '{')
	if start < 0 {
		return nil, fmt.Errorf("объект после %q не найден", varName)
	}
	start += idx
	depth := 0
	inStr := false
	escaped := false
	for i := start; i < len(html); i++ {
		ch := html[i]
		if inStr {
			if escaped {
				escaped = false
				continue
			}
			switch ch {
			case '\\':
				escaped = true
			case '"':
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				return []byte(html[start : i+1]), nil
			}
		}
	}
	return nil, fmt.Errorf("незакрытый JSON-объект после %q", varName)
}

// ParseISODuration разбирает длительность ISO 8601 (PT1H2M3S) в секунды.
func ParseISODuration(s string) float64 {
	if !strings.HasPrefix(s, "PT") {
		return 0
	}
	s = s[2:]
	var total float64
	num := ""
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= '0' && c <= '9') || c == '.' {
			num += string(c)
			continue
		}
		v, _ := strconv.ParseFloat(num, 64)
		num = ""
		switch c {
		case 'H':
			total += v * 3600
		case 'M':
			total += v * 60
		case 'S':
			total += v
		}
	}
	return total
}

// ParseByteSize разбирает размер или лимит скорости вида "500K", "2.5M", "1G"
// в байты (аналог parse_filesize из yt-dlp).
func ParseByteSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, nil
	}
	s = strings.TrimSuffix(s, "B")
	s = strings.TrimSuffix(s, "I")
	mult := float64(1)
	if len(s) > 0 {
		switch s[len(s)-1] {
		case 'K':
			mult = 1024
			s = s[:len(s)-1]
		case 'M':
			mult = 1024 * 1024
			s = s[:len(s)-1]
		case 'G':
			mult = 1024 * 1024 * 1024
			s = s[:len(s)-1]
		}
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("некорректный размер %q", s)
	}
	return int64(v * mult), nil
}

// ParsePlaylistItems разбирает спецификацию --playlist-items (1-индексировано, как в yt-dlp),
// например "1,3,5:8", ":3", "2:", "1:10:2" и возвращает 0-индексированные позиции в [0, total).
func ParsePlaylistItems(spec string, total int) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if total <= 0 {
		return nil, nil
	}
	if spec == "" {
		out := make([]int, total)
		for i := 0; i < total; i++ {
			out[i] = i
		}
		return out, nil
	}
	seen := map[int]bool{}
	var out []int
	add := func(idx int) {
		if idx < 0 || idx >= total || seen[idx] {
			return
		}
		seen[idx] = true
		out = append(out, idx)
	}

	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, ":") {
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("некорректный индекс плейлиста %q", part)
			}
			if n < 0 {
				add(total + n)
			} else if n > 0 {
				add(n - 1)
			}
			continue
		}

		seg := strings.Split(part, ":")
		if len(seg) > 3 {
			return nil, fmt.Errorf("некорректный диапазон %q", part)
		}
		start, end, step := 1, total, 1
		if seg[0] != "" {
			v, err := strconv.Atoi(seg[0])
			if err != nil {
				return nil, fmt.Errorf("некорректное начало диапазона %q", part)
			}
			start = v
		}
		if len(seg) >= 2 && seg[1] != "" {
			v, err := strconv.Atoi(seg[1])
			if err != nil {
				return nil, fmt.Errorf("некорректный конец диапазона %q", part)
			}
			end = v
		}
		if len(seg) == 3 && seg[2] != "" {
			v, err := strconv.Atoi(seg[2])
			if err != nil || v == 0 {
				return nil, fmt.Errorf("некорректный шаг диапазона %q", part)
			}
			step = v
		}
		if start < 0 {
			start = total + start + 1
		}
		if end < 0 {
			end = total + end + 1
		}
		if step > 0 {
			for i := start; i <= end; i += step {
				add(i - 1)
			}
		} else {
			for i := start; i >= end; i += step {
				add(i - 1)
			}
		}
	}
	return out, nil
}

// MustUnmarshal — json.Unmarshal с понятной ошибкой.
func MustUnmarshal(data []byte, v any) error {
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("разбор JSON: %w", err)
	}
	return nil
}

// AtoiDefault — безопасный atoi со значением по умолчанию.
func AtoiDefault(s string, def int) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return v
}

// ParseInt64 — безопасный ParseInt (для строк вроде contentLength).
func ParseInt64(s string) int64 {
	v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return v
}
