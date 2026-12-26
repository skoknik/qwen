package downloader

import "testing"

func TestParseMPDSegmentTimeline(t *testing.T) {
	mpd := `<?xml version="1.0" encoding="UTF-8"?>
<MPD>
  <Period>
    <AdaptationSet mimeType="video/mp4" codecs="avc1.640028">
      <SegmentTemplate initialization="init-$RepresentationID$.mp4" media="seg-$RepresentationID$-$Number$.m4s" startNumber="1">
        <SegmentTimeline>
          <S t="0" d="4000" r="2"/>
        </SegmentTimeline>
      </SegmentTemplate>
      <Representation id="1080p" bandwidth="4500000" width="1920" height="1080"/>
    </AdaptationSet>
  </Period>
</MPD>`

	reps, err := ParseMPD(mpd, "https://cdn.example.com/live/manifest.mpd")
	if err != nil {
		t.Fatalf("ParseMPD: %v", err)
	}
	if len(reps) != 1 {
		t.Fatalf("ожидалось 1 представление, получено %d", len(reps))
	}
	r := reps[0]
	if r.Height != 1080 || r.InitURL != "https://cdn.example.com/live/init-1080p.mp4" {
		t.Fatalf("неожиданное представление: %+v", r)
	}
	if len(r.Segments) != 3 {
		t.Fatalf("ожидалось 3 сегмента, получено %d: %v", len(r.Segments), r.Segments)
	}
	if r.Segments[2] != "https://cdn.example.com/live/seg-1080p-3.m4s" {
		t.Fatalf("неверный URL 3-го сегмента: %s", r.Segments[2])
	}
}

func TestParseMPDSegmentList(t *testing.T) {
	mpd := `<MPD><Period><AdaptationSet mimeType="audio/mp4">
      <Representation id="a1" bandwidth="128000">
        <SegmentList>
          <Initialization sourceURL="audio_init.mp4"/>
          <SegmentURL media="a_1.m4s"/>
          <SegmentURL media="a_2.m4s"/>
        </SegmentList>
      </Representation>
    </AdaptationSet></Period></MPD>`

	reps, err := ParseMPD(mpd, "https://example.com/stream/doc.mpd")
	if err != nil {
		t.Fatalf("ParseMPD: %v", err)
	}
	if len(reps) != 1 || len(reps[0].Segments) != 2 {
		t.Fatalf("неожиданный результат: %+v", reps)
	}
	if reps[0].InitURL != "https://example.com/stream/audio_init.mp4" {
		t.Fatalf("InitURL=%q", reps[0].InitURL)
	}
}
