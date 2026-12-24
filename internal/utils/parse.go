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
	// ищем первую '{' после имени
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
		case '{', '[', '(':
			if ch != '(' {
				depth++
			}
		case '}', ']', ')':
			if ch != ')' {
				depth--
				if depth == 0 {
					return []byte(html[start : i+1]), nil
				}
			}
		}
	}
	return nil, fmt.Errorf("непровершённый (незакрытый) JSON-объект после %q", varName)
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
		if c >= '0' && c <= '9' || c == '.' {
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

// MustUnmarshal — json.Unmarshal с понятной ошибкой.
func MustUnmarshal(data []byte, v any) error {
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("разбор JSON: %w", err)
	}
	return nil
}

// AtoiDefault безопасный atoi.
func AtoiDefault(s string, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

// ParseInt64 безопасный ParseInt (для строк вроде contentLength).
func ParseInt64(s string) int64 {
	v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return v
}
