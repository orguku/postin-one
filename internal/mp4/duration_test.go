package mp4

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func box(kind string, body []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(8+len(body)))
	return append(append(out, kind...), body...)
}

func TestSeconds(t *testing.T) {
	mvhd := make([]byte, 100)
	binary.BigEndian.PutUint32(mvhd[12:], 1000)
	binary.BigEndian.PutUint32(mvhd[16:], 12500)
	file := append(box("ftyp", []byte("isom")), box("moov", box("mvhd", mvhd))...)

	got, err := Seconds(bytes.NewReader(file), int64(len(file)))
	if err != nil || got != 12.5 {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range [][]byte{nil, []byte("not a video at all"), file[:20], box("moov", nil)} {
		if _, err := Seconds(bytes.NewReader(bad), int64(len(bad))); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
