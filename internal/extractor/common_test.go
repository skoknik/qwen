package extractor

import "testing"

func TestCommonMetaAndProtocols(t *testing.T) {
	html := `<html><head>
		<meta property="og:title" content="Test &amp; Demo">
		<meta name="description" content="Sample desc">
		<meta property="og:video:secure_url" content="https://cdn.example.com/v.mp4">
	</head></html>`

	if got := OGSearchTitle(html); got != "Test & Demo" {
		t.Fatalf("OGSearchTitle = %q", got)
	}
	if got := OGSearchVideoURL(html); got != "https://cdn.example.com/v.mp4" {
		t.Fatalf("OGSearchVideoURL = %q", got)
	}
	if err := CheckCommonMistake("https://www.youtube.com/watch"); err == nil {
		t.Fatal("ожидалась ошибка для watch без ?v=")
	}
	info, ok, err := MatchCommonProtocol("rtmp://live.example.com/app/stream1")
	if err != nil || !ok || info.Formats[0].Protocol != "rtmp" {
		t.Fatalf("MatchCommonProtocol rtmp: ok=%v err=%v info=%+v", ok, err, info)
	}
}
