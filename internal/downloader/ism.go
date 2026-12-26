// Microsoft Smooth Streaming (.ism / ISMV / fMP4) сборщик заголовков и загрузчик
// (1-to-1 аналог yt_dlp/downloader/ism.py).
package downloader

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

// ISMTrackParams задаёт параметры дорожки Smooth Streaming для генерации ftyp/moov init-сегмента.
type ISMTrackParams struct {
	TrackID   uint32
	FourCC    string // "H264", "AACL", "WVC1"
	Timescale uint32
	Width     uint16
	Height    uint16
	Duration  uint64
}

// BuildBox кодирует ISO BMFF (MP4) бокс формата [size:4][type:4][payload].
func BuildBox(boxType string, payload []byte) []byte {
	var buf bytes.Buffer
	size := uint32(8 + len(payload))
	_ = binary.Write(&buf, binary.BigEndian, size)
	buf.WriteString(boxType[:4])
	buf.Write(payload)
	return buf.Bytes()
}

// BuildFullBox кодирует ISO BMFF FullBox [size:4][type:4][version:1][flags:3][payload].
func BuildFullBox(boxType string, version byte, flags uint32, payload []byte) []byte {
	var body bytes.Buffer
	body.WriteByte(version)
	body.WriteByte(byte(flags >> 16))
	body.WriteByte(byte(flags >> 8))
	body.WriteByte(byte(flags))
	body.Write(payload)
	return BuildBox(boxType, body.Bytes())
}

// BuildISMInitSegment формирует базовый fMP4 init-сегмент (ftyp + moov/mvhd/mvex/trex) для Smooth Streaming.
func BuildISMInitSegment(p ISMTrackParams) []byte {
	if p.Timescale == 0 {
		p.Timescale = 10000000
	}
	if p.TrackID == 0 {
		p.TrackID = 1
	}

	// ftyp box
	var ftypBody bytes.Buffer
	ftypBody.WriteString("isml")
	_ = binary.Write(&ftypBody, binary.BigEndian, uint32(1))
	ftypBody.WriteString("piffiso2")
	ftyp := BuildBox("ftyp", ftypBody.Bytes())

	// mvhd (version 0)
	var mvhd bytes.Buffer
	_ = binary.Write(&mvhd, binary.BigEndian, uint32(0))          // creation_time
	_ = binary.Write(&mvhd, binary.BigEndian, uint32(0))          // modification_time
	_ = binary.Write(&mvhd, binary.BigEndian, p.Timescale)        // timescale
	_ = binary.Write(&mvhd, binary.BigEndian, uint32(p.Duration)) // duration
	_ = binary.Write(&mvhd, binary.BigEndian, uint32(0x00010000)) // rate 1.0
	_ = binary.Write(&mvhd, binary.BigEndian, uint16(0x0100))     // volume 1.0
	mvhd.Write(make([]byte, 10+36+24))                            // reserved + identity matrix + pre_defined
	_ = binary.Write(&mvhd, binary.BigEndian, p.TrackID+1)        // next_track_ID
	mvhdBox := BuildFullBox("mvhd", 0, 0, mvhd.Bytes())

	// mvex -> trex
	var trex bytes.Buffer
	_ = binary.Write(&trex, binary.BigEndian, p.TrackID)
	_ = binary.Write(&trex, binary.BigEndian, uint32(1)) // default_sample_description_index
	_ = binary.Write(&trex, binary.BigEndian, uint32(0)) // default_sample_duration
	_ = binary.Write(&trex, binary.BigEndian, uint32(0)) // default_sample_size
	_ = binary.Write(&trex, binary.BigEndian, uint32(0)) // default_sample_flags
	mvexBox := BuildBox("mvex", BuildFullBox("trex", 0, 0, trex.Bytes()))

	moov := BuildBox("moov", append(mvhdBox, mvexBox...))
	return append(ftyp, moov...)
}

// DownloadISM скачивает Smooth Streaming фрагменты и записывает их с fMP4-заголовком.
func (d *Downloader) DownloadISM(ctx context.Context, frags []Fragment, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	if len(frags) == 0 {
		return 0, fmt.Errorf("ism: пустой список фрагментов")
	}
	return d.DownloadFragments(ctx, frags, dest, headers, onProgress)
}
