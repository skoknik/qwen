package options

import (
	"fmt"
	"sort"
	"strings"
)

// CompatOptions представляет набор опций совместимости --compat-options
// (1-to-1 с yt-dlp: all, youtube-dl, youtube-dlc, filename, format-sort,
// format-spec, no-live-chat, no-direct-merge, playlist-index, list-formats и т.д.).
type CompatOptions struct {
	enabled map[string]bool
}

var compatGroups = map[string][]string{
	"youtube-dl": {
		"filename",
		"format-sort",
		"format-spec",
		"no-live-chat",
		"no-direct-merge",
		"playlist-index",
		"list-formats",
		"no-certifi",
		"prefer-vp9-sort",
		"no-youtube-channel-redirect",
		"no-youtube-unavailable-videos",
		"no-attach-info-json",
		"multistreams",
	},
	"youtube-dlc": {
		"filename",
		"format-sort",
		"no-live-chat",
		"playlist-index",
		"list-formats",
	},
}

// ParseCompatOptions разбирает CSV-список --compat-options с поддержкой мета-групп
// ("all", "youtube-dl", "youtube-dlc") и отрицаний ("-filename", "-format-sort").
func ParseCompatOptions(spec string) *CompatOptions {
	co := &CompatOptions{enabled: map[string]bool{}}
	for _, tok := range strings.Split(spec, ",") {
		tok = strings.ToLower(strings.TrimSpace(tok))
		if tok == "" {
			continue
		}
		neg := false
		if strings.HasPrefix(tok, "-") {
			neg = true
			tok = strings.TrimPrefix(tok, "-")
		}
		if tok == "all" {
			for _, list := range compatGroups {
				for _, opt := range list {
					if neg {
						delete(co.enabled, opt)
					} else {
						co.enabled[opt] = true
					}
				}
			}
			continue
		}
		if group, ok := compatGroups[tok]; ok {
			for _, opt := range group {
				if neg {
					delete(co.enabled, opt)
				} else {
					co.enabled[opt] = true
				}
			}
			continue
		}
		if neg {
			delete(co.enabled, tok)
		} else {
			co.enabled[tok] = true
		}
	}
	return co
}

// Has возвращает true, если опция совместимости name активна.
func (c *CompatOptions) Has(name string) bool {
	if c == nil {
		return false
	}
	return c.enabled[strings.ToLower(strings.TrimSpace(name))]
}

// List возвращает отсортированный список всех активных опций совместимости.
func (c *CompatOptions) List() []string {
	if c == nil || len(c.enabled) == 0 {
		return nil
	}
	out := make([]string, 0, len(c.enabled))
	for k, v := range c.enabled {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// PostprocessorSpec представляет один вызов --use-postprocessor NAME[:K1=V1;K2=V2].
type PostprocessorSpec struct {
	Name string
	Args map[string]string
}

// ParseUsePostprocessor разбирает строку --use-postprocessor (например:
// "SponsorBlock:categories=sponsor;when=after_move,XAttrMetadata").
func ParseUsePostprocessor(spec string) ([]PostprocessorSpec, error) {
	if strings.TrimSpace(spec) == "" {
		return nil, nil
	}
	var out []PostprocessorSpec
	for _, entry := range strings.Split(spec, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		name := entry
		args := map[string]string{}
		if idx := strings.IndexByte(entry, ':'); idx >= 0 {
			name = strings.TrimSpace(entry[:idx])
			rawArgs := strings.TrimSpace(entry[idx+1:])
			for _, kv := range strings.Split(rawArgs, ";") {
				kv = strings.TrimSpace(kv)
				if kv == "" {
					continue
				}
				eq := strings.IndexByte(kv, '=')
				if eq <= 0 {
					return nil, fmt.Errorf("use-postprocessor: ожидается ключ=значение в %q", kv)
				}
				args[strings.TrimSpace(kv[:eq])] = strings.TrimSpace(kv[eq+1:])
			}
		}
		if name == "" {
			return nil, fmt.Errorf("use-postprocessor: пустое имя постпроцессора в %q", entry)
		}
		out = append(out, PostprocessorSpec{Name: name, Args: args})
	}
	return out, nil
}
