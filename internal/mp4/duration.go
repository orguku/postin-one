// Package mp4 reads the duration of an MP4 file from its moov/mvhd box.
package mp4

import (
	"encoding/binary"
	"errors"
	"io"
)

var ErrInvalid = errors.New("not a readable MP4 video")

const maxBoxes = 1000

// Seconds returns the movie duration of an MP4 of the given size.
func Seconds(r io.ReaderAt, size int64) (float64, error) {
	moov, moovEnd, err := find(r, 0, size, "moov")
	if err != nil {
		return 0, err
	}
	body, bodyEnd, err := find(r, moov, moovEnd, "mvhd")
	if err != nil {
		return 0, err
	}
	buf := make([]byte, 32)
	n := min(int64(len(buf)), bodyEnd-body)
	if _, err := r.ReadAt(buf[:n], body); err != nil {
		return 0, ErrInvalid
	}
	var scale uint32
	var duration uint64
	switch {
	case buf[0] == 0 && n >= 20:
		scale = binary.BigEndian.Uint32(buf[12:])
		duration = uint64(binary.BigEndian.Uint32(buf[16:]))
	case buf[0] == 1 && n >= 32:
		scale = binary.BigEndian.Uint32(buf[20:])
		duration = binary.BigEndian.Uint64(buf[24:])
	default:
		return 0, ErrInvalid
	}
	if scale == 0 || duration == 0 {
		return 0, ErrInvalid
	}
	return float64(duration) / float64(scale), nil
}

// find returns the body range of the first box of that type in [start, end).
func find(r io.ReaderAt, start, end int64, kind string) (int64, int64, error) {
	head := make([]byte, 16)
	// a real video has a handful of boxes; the limit stops a crafted file
	for pos, seen := start, 0; pos+8 <= end && seen < maxBoxes; seen++ {
		if _, err := r.ReadAt(head[:8], pos); err != nil {
			break
		}
		length, header := int64(binary.BigEndian.Uint32(head)), int64(8)
		switch length {
		case 0:
			length = end - pos
		case 1:
			if _, err := r.ReadAt(head[8:], pos+8); err != nil {
				return 0, 0, ErrInvalid
			}
			length, header = int64(binary.BigEndian.Uint64(head[8:])), 16
		}
		if length < header || length > end-pos {
			break
		}
		if string(head[4:8]) == kind {
			return pos + header, pos + length, nil
		}
		pos += length
	}
	return 0, 0, ErrInvalid
}
