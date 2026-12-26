package downloader

import (
	"bytes"
	"testing"
)

func TestBuildISMInitSegment(t *testing.T) {
	seg := BuildISMInitSegment(ISMTrackParams{
		TrackID:   1,
		FourCC:    "H264",
		Timescale: 10000000,
		Width:     1920,
		Height:    1080,
		Duration:  600000000,
	})
	if !bytes.Contains(seg, []byte("ftyp")) || !bytes.Contains(seg, []byte("moov")) || !bytes.Contains(seg, []byte("trex")) {
		t.Fatalf("отсутствуют обязательные ISO BMFF боксы (len=%d)", len(seg))
	}
}
