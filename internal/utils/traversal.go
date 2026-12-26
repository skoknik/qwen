package utils

import "strconv"

// Traverse — 1-to-1 аналог traverse_obj из yt_dlp/utils/traversal.py:
// безопасный обход вложенных map[string]any и []any без паник по цепочке ключей (string или int).
func Traverse(root any, path ...any) any {
	cur := root
	for _, step := range path {
		if cur == nil {
			return nil
		}
		switch s := step.(type) {
		case string:
			m, ok := cur.(map[string]any)
			if !ok {
				return nil
			}
			cur = m[s]
		case int:
			arr, ok := cur.([]any)
			if !ok {
				return nil
			}
			idx := s
			if idx < 0 {
				idx = len(arr) + idx
			}
			if idx < 0 || idx >= len(arr) {
				return nil
			}
			cur = arr[idx]
		default:
			return nil
		}
	}
	return cur
}

// TraverseObj — алиас Traverse для 1-to-1 соответствия с traverse_obj из yt_dlp/utils/traversal.py.
func TraverseObj(root any, path ...any) any {
	return Traverse(root, path...)
}

// TraverseString возвращает строковое значение по пути или "".
func TraverseString(root any, path ...any) string {
	v := Traverse(root, path...)
	switch s := v.(type) {
	case string:
		return s
	case float64:
		return strconv.FormatFloat(s, 'f', -1, 64)
	default:
		return ""
	}
}

// TraverseFloat возвращает числовое значение float64 по пути или 0.
func TraverseFloat(root any, path ...any) float64 {
	v := Traverse(root, path...)
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	default:
		return 0
	}
}
