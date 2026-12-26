package youtube

import "testing"

func TestParseSearchSpec(t *testing.T) {
	q, lim, ok := ParseSearchSpec("ytsearch:golang concurrency")
	if !ok || q != "golang concurrency" || lim != 1 {
		t.Fatalf("got (%q, %d, %v)", q, lim, ok)
	}
	q, lim, ok = ParseSearchSpec("ytsearch5:lofi beats")
	if !ok || q != "lofi beats" || lim != 5 {
		t.Fatalf("got (%q, %d, %v)", q, lim, ok)
	}
	q, lim, ok = ParseSearchSpec("ytsearchall:rust")
	if !ok || q != "rust" || lim != 0 {
		t.Fatalf("got (%q, %d, %v)", q, lim, ok)
	}
	if _, _, ok := ParseSearchSpec("https://youtube.com/watch?v=dQw4w9WgXcQ"); ok {
		t.Fatal("обычный URL не должен определяться как ytsearch")
	}
}

func TestParseSearchResults(t *testing.T) {
	raw := []byte(`{
		"contents": {
			"twoColumnSearchResultsRenderer": {
				"primaryContents": {
					"sectionListRenderer": {
						"contents": [{
							"itemSectionRenderer": {
								"contents": [
									{"videoRenderer": {"videoId": "abc12345678", "title": {"runs": [{"text": "Go Concurrency"}]}, "ownerText": {"runs": [{"text": "GopherCon"}]}, "lengthText": {"simpleText": "12:34"}}},
									{"videoRenderer": {"videoId": "def12345678", "title": {"simpleText": "Go Generics"}, "ownerText": {"simpleText": "Go Team"}, "lengthText": {"simpleText": "1:02:03"}}}
								]
							}
						}]
					}
				}
			}
		}
	}`)

	entries := ParseSearchResults(raw, 2)
	if len(entries) != 2 {
		t.Fatalf("ожидалось 2 видео, получено %d", len(entries))
	}
	if entries[0].ID != "abc12345678" || entries[0].Title != "Go Concurrency" || entries[0].Duration != 754 {
		t.Fatalf("неожиданный первый результат: %+v", entries[0])
	}
	if entries[1].Duration != 3723 {
		t.Fatalf("Duration второго видео = %v, want 3723", entries[1].Duration)
	}
}
