package downloader

import (
	"encoding/binary"
	"testing"
)

func TestParseF4MAndABST(t *testing.T) {
	xml := `<?xml version="1.0"?>
<manifest>
  <baseURL>https://cdn.example.com/hds/</baseURL>
  <bootstrapInfo id="b1">AAAAH2Fic3QAAAAAAAAAACAAAAPoAAAAAAAAAAo=</bootstrapInfo>
  <media url="stream_1080" bitrate="3000" bootstrapInfoId="b1"/>
</manifest>`

	medias, err := ParseF4M(xml, "https://cdn.example.com/manifest.f4m")
	if err != nil {
		t.Fatalf("ParseF4M: %v", err)
	}
	if len(medias) != 1 || medias[0].Bitrate != 3000 || medias[0].URL != "https://cdn.example.com/hds/stream_1080" {
		t.Fatalf("неожиданный результат ParseF4M: %+v", medias)
	}

	box := make([]byte, 32)
	binary.BigEndian.PutUint32(box[0:4], 32)
	copy(box[4:8], "abst")
	box[16] = 0x20 // live
	binary.BigEndian.PutUint32(box[17:21], 1000)
	binary.BigEndian.PutUint64(box[21:29], 5000)

	bs, err := ParseABSTBox(box)
	if err != nil {
		t.Fatalf("ParseABSTBox: %v", err)
	}
	if !bs.Live || bs.Timescale != 1000 || bs.CurrentMediaTime != 5000 {
		t.Fatalf("неожиданный abst: %+v", bs)
	}
}
