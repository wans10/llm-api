package common

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestParseMP4Duration(t *testing.T) {
	// Construct a dummy MP4 file containing:
	// ftyp box (size 16)
	// moov box (size 108)
	//   mvhd box (size 100) inside moov

	buf := new(bytes.Buffer)

	// 1. ftyp box
	binary.Write(buf, binary.BigEndian, uint32(16)) // size
	buf.WriteString("ftyp")                         // type
	buf.WriteString("mp42")                         // major brand
	binary.Write(buf, binary.BigEndian, uint32(0))  // minor version

	// 2. moov box header
	binary.Write(buf, binary.BigEndian, uint32(108)) // size
	buf.WriteString("moov")                          // type

	// 3. mvhd box header (inside moov)
	binary.Write(buf, binary.BigEndian, uint32(100)) // size
	buf.WriteString("mvhd")                          // type

	// mvhd payload: version 0 (4 bytes version/flags + 8 bytes times + 4 bytes timescale + 4 bytes duration)
	binary.Write(buf, binary.BigEndian, uint8(0))    // version
	binary.Write(buf, binary.BigEndian, uint8(0))    // flag
	binary.Write(buf, binary.BigEndian, uint8(0))    // flag
	binary.Write(buf, binary.BigEndian, uint8(0))    // flag
	binary.Write(buf, binary.BigEndian, uint32(100)) // creation time
	binary.Write(buf, binary.BigEndian, uint32(101)) // modification time
	binary.Write(buf, binary.BigEndian, uint32(1000)) // timescale = 1000 Hz
	binary.Write(buf, binary.BigEndian, uint32(8500)) // duration = 8500 (8.5 seconds)

	// remaining dummy bytes for mvhd (to match size 100: header 8 + version/flags 4 + times/timescale/duration 16 = 28. remaining 72 bytes)
	buf.Write(make([]byte, 72))

	r := bytes.NewReader(buf.Bytes())
	duration, err := ParseMP4Duration(r)
	if err != nil {
		t.Fatalf("ParseMP4Duration failed: %v", err)
	}

	expected := 8.5
	if duration != expected {
		t.Errorf("Expected duration %f, got %f", expected, duration)
	}
}

func TestParseMP4DurationVersion1(t *testing.T) {
	// Construct a dummy MP4 file containing:
	// moov box (size 120)
	//   mvhd box (size 112) version 1 inside moov

	buf := new(bytes.Buffer)

	// 1. moov box header
	binary.Write(buf, binary.BigEndian, uint32(120)) // size
	buf.WriteString("moov")                          // type

	// 2. mvhd box header (inside moov)
	binary.Write(buf, binary.BigEndian, uint32(112)) // size
	buf.WriteString("mvhd")                          // type

	// mvhd payload: version 1 (4 bytes version/flags + 16 bytes times + 4 bytes timescale + 8 bytes duration)
	binary.Write(buf, binary.BigEndian, uint8(1))    // version
	binary.Write(buf, binary.BigEndian, uint8(0))    // flag
	binary.Write(buf, binary.BigEndian, uint8(0))    // flag
	binary.Write(buf, binary.BigEndian, uint8(0))    // flag
	binary.Write(buf, binary.BigEndian, uint64(100)) // creation time
	binary.Write(buf, binary.BigEndian, uint64(101)) // modification time
	binary.Write(buf, binary.BigEndian, uint32(1000)) // timescale = 1000 Hz
	binary.Write(buf, binary.BigEndian, uint64(9500)) // duration = 9500 (9.5 seconds)

	// remaining dummy bytes for mvhd
	buf.Write(make([]byte, 80))

	r := bytes.NewReader(buf.Bytes())
	duration, err := ParseMP4Duration(r)
	if err != nil {
		t.Fatalf("ParseMP4Duration failed: %v", err)
	}

	expected := 9.5
	if duration != expected {
		t.Errorf("Expected duration %f, got %f", expected, duration)
	}
}
