package common

import (
	"encoding/binary"
	"errors"
	"io"
)

// ParseMP4Duration parses the duration in seconds from an MP4 reader by searching for the 'mvhd' atom.
func ParseMP4Duration(r io.ReadSeeker) (float64, error) {
	_, err := r.Seek(0, io.SeekStart)
	if err != nil {
		return 0, err
	}

	return findAndParseMvhd(r, 0)
}

func findAndParseMvhd(r io.ReadSeeker, maxOffset int64) (float64, error) {
	var header [8]byte
	for {
		currentPos, err := r.Seek(0, io.SeekCurrent)
		if err != nil {
			return 0, err
		}
		if maxOffset > 0 && currentPos >= maxOffset {
			break
		}

		_, err = io.ReadFull(r, header[:])
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return 0, err
		}

		size := int64(binary.BigEndian.Uint32(header[0:4]))
		boxType := string(header[4:8])

		if size == 1 {
			var largeSizeBuf [8]byte
			_, err = io.ReadFull(r, largeSizeBuf[:])
			if err != nil {
				return 0, err
			}
			size = int64(binary.BigEndian.Uint64(largeSizeBuf[:]))
		} else if size == 0 {
			// Extends to EOF.
			// If box is moov, parse recursively until EOF.
			if boxType == "moov" {
				return findAndParseMvhd(r, 0)
			}
			break
		}

		if boxType == "moov" {
			// Recursively parse moov container
			moovEnd := currentPos + size
			duration, err := findAndParseMvhd(r, moovEnd)
			if err == nil {
				return duration, nil
			}
			// Fallback and skip moov
			_, err = r.Seek(moovEnd, io.SeekStart)
			if err != nil {
				return 0, err
			}
			continue
		}

		if boxType == "mvhd" {
			// Read mvhd payload
			// mvhd version is 1 byte at payload offset 0, flags are 3 bytes.
			var versionAndFlags [4]byte
			_, err = io.ReadFull(r, versionAndFlags[:])
			if err != nil {
				return 0, err
			}

			version := versionAndFlags[0]
			if version == 0 {
				// uint32 creation_time
				// uint32 modification_time
				// uint32 timescale
				// uint32 duration
				var buf [16]byte
				_, err = io.ReadFull(r, buf[:])
				if err != nil {
					return 0, err
				}
				timescale := binary.BigEndian.Uint32(buf[8:12])
				duration := binary.BigEndian.Uint32(buf[12:16])
				if timescale == 0 {
					return 0, errors.New("invalid timescale 0 in mvhd")
				}
				return float64(duration) / float64(timescale), nil
			} else if version == 1 {
				// uint64 creation_time
				// uint64 modification_time
				// uint32 timescale
				// uint64 duration
				var buf [28]byte
				_, err = io.ReadFull(r, buf[:])
				if err != nil {
					return 0, err
				}
				timescale := binary.BigEndian.Uint32(buf[16:20])
				duration := binary.BigEndian.Uint64(buf[20:28])
				if timescale == 0 {
					return 0, errors.New("invalid timescale 0 in mvhd")
				}
				return float64(duration) / float64(timescale), nil
			}
			return 0, errors.New("unsupported mvhd version")
		}

		// Skip box payload
		_, err = r.Seek(currentPos+size, io.SeekStart)
		if err != nil {
			return 0, err
		}
	}

	return 0, errors.New("mvhd atom not found in mp4")
}
