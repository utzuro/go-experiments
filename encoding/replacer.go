package main

import (
	"bytes"
	"io"

	enc "golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func replacer(text string) ([]byte, error) {

	jenc := japanese.ShiftJIS.NewEncoder()
	repl := enc.ReplaceUnsupported(jenc)

	buf := bytes.NewBuffer([]byte(text)) // Readerだからbuf入力
	tr := transform.NewReader(buf, repl)
	return io.ReadAll(tr)
}
