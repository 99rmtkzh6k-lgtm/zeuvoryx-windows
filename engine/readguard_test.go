package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"unicode/utf16"
)

func TestGuardedReaderCancelled(t *testing.T) {
	ctx, c := context.WithCancel(context.Background())
	c()
	_, e := io.ReadAll(guardedReader{ctx, bytes.NewReader([]byte("test"))})
	if !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func TestGuardedReaderNormal(t *testing.T) {
	b, e := io.ReadAll(guardedReader{context.Background(), bytes.NewReader([]byte("test"))})
	if e != nil || string(b) != "test" {
		t.Fatal(b, e)
	}
}
func TestUTF16Scripts(t *testing.T) {
	text := "example script"
	for _, o := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		b := []byte{0, 0}
		o.PutUint16(b, 0xfeff)
		for _, u := range utf16.Encode([]rune(text)) {
			p := []byte{0, 0}
			o.PutUint16(p, u)
			b = append(b, p...)
		}
		if string(normalizeScriptSample(b)) != text {
			t.Fatal("bad decode")
		}
	}
	raw := []byte{'M', 'Z', 0, 0}
	if !bytes.Equal(normalizeScriptSample(raw), raw) {
		t.Fatal("binary changed")
	}
}