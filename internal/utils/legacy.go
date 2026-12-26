// 1-to-1 реализация yt_dlp/utils/_legacy.py и хелперов приведения типов из _utils.py:
// StrOrNone, IntOrNone, FloatOrNone, URLOrNone, StripOrNone, RemoveStart, RemoveEnd.
package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// StrOrNone возвращает строковое представление v или "" при nil (аналог str_or_none).
func StrOrNone(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

// StripOrNone обрезает пробелы или возвращает "" (аналог strip_or_none).
func StripOrNone(v any) string {
	return strings.TrimSpace(StrOrNone(v))
}

// IntOrNone безопасно преобразует v в int64 с масштабом scale (аналог int_or_none).
func IntOrNone(v any, scale int64) (int64, bool) {
	if v == nil {
		return 0, false
	}
	if scale == 0 {
		scale = 1
	}
	switch x := v.(type) {
	case int:
		return int64(x) / scale, true
	case int64:
		return x / scale, true
	case float64:
		return int64(x) / scale, true
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err != nil {
			f, ferr := strconv.ParseFloat(strings.TrimSpace(x), 64)
			if ferr != nil {
				return 0, false
			}
			return int64(f) / scale, true
		}
		return n / scale, true
	default:
		return 0, false
	}
}

// FloatOrNone безопасно преобразует v в float64 (аналог float_or_none).
func FloatOrNone(v any, scale float64) (float64, bool) {
	if v == nil {
		return 0, false
	}
	if scale == 0 {
		scale = 1
	}
	switch x := v.(type) {
	case float64:
		return x / scale, true
	case int:
		return float64(x) / scale, true
	case int64:
		return float64(x) / scale, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return 0, false
		}
		return f / scale, true
	default:
		return 0, false
	}
}

// URLOrNone возвращает строку, только если она начинается с http:// или https:// (аналог url_or_none).
func URLOrNone(v any) string {
	s := StripOrNone(v)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return s
	}
	return ""
}

// RemoveStart удаляет префикс start из s, если он присутствует (аналог remove_start).
func RemoveStart(s, start string) string {
	return strings.TrimPrefix(s, start)
}

// RemoveEnd удаляет суффикс end из s, если он присутствует (аналог remove_end).
func RemoveEnd(s, end string) string {
	return strings.TrimSuffix(s, end)
}
