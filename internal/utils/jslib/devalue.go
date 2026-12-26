// Package jslib — 1-to-1 аналог yt_dlp/utils/jslib/devalue.py:
// декодер сериализованного формата SvelteKit `devalue` (индексированные графы ссылок).
package jslib

import (
	"encoding/json"
	"fmt"
)

// ParseDevalue декодирует JSON-массив формата SvelteKit devalue (например `[{"a":1,"b":2},"hello",42]`)
// в дерево Go-значений с разрешением всех индексных ссылок.
func ParseDevalue(raw []byte) (any, error) {
	var arr []any
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, fmt.Errorf("devalue: %w", err)
	}
	if len(arr) == 0 {
		return nil, nil
	}
	cache := make([]any, len(arr))
	visited := make([]bool, len(arr))

	var hydrate func(idx int) any
	hydrate = func(idx int) any {
		if idx < 0 || idx >= len(arr) {
			return nil
		}
		if visited[idx] {
			return cache[idx]
		}
		visited[idx] = true
		val := arr[idx]
		switch v := val.(type) {
		case map[string]any:
			out := make(map[string]any, len(v))
			cache[idx] = out
			for k, rawRef := range v {
				if ref, ok := asIndex(rawRef); ok {
					out[k] = hydrate(ref)
				} else {
					out[k] = rawRef
				}
			}
			return out
		case []any:
			out := make([]any, len(v))
			cache[idx] = out
			for i, rawRef := range v {
				if ref, ok := asIndex(rawRef); ok {
					out[i] = hydrate(ref)
				} else {
					out[i] = rawRef
				}
			}
			return out
		default:
			cache[idx] = v
			return v
		}
	}
	return hydrate(0), nil
}

func asIndex(v any) (int, bool) {
	f, ok := v.(float64)
	if !ok {
		return 0, false
	}
	i := int(f)
	if float64(i) != f || i < 0 {
		return 0, false
	}
	return i, true
}
