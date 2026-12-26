// Package extractor — 1-to-1 соответствие yt_dlp/extractor/extractors.py и _extractors.py:
// функции перечисления и поиска зарегистрированных классов InfoExtractor.
package extractor

import "strings"

// GenExtractorClasses возвращает список всех зарегистрированных экстракторов
// (1-to-1 аналог gen_extractor_classes() из yt_dlp/extractor/__init__.py).
func GenExtractorClasses() []Extractor {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Extractor, len(registry))
	copy(out, registry)
	return out
}

// ListExtractorClasses возвращает список зарегистрированных экстракторов
// (1-to-1 аналог list_extractor_classes() из yt_dlp/extractor/__init__.py).
func ListExtractorClasses() []Extractor {
	return GenExtractorClasses()
}

// GetInfoExtractor находит зарегистрированный экстрактор по имени ieName
// (1-to-1 аналог get_info_extractor(ie_name) из yt_dlp/extractor/__init__.py).
func GetInfoExtractor(ieName string) (Extractor, bool) {
	target := strings.ToLower(strings.TrimSpace(ieName))
	target = strings.TrimSuffix(target, "ie")
	mu.RLock()
	defer mu.RUnlock()
	for _, e := range registry {
		n := strings.ToLower(e.Name())
		if n == target || n+"ie" == strings.ToLower(strings.TrimSpace(ieName)) {
			return e, true
		}
	}
	return nil, false
}
