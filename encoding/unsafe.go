package main

import (
	"bytes"
	"io"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func unsafe(text string) ([]byte, error) {

	jenc := japanese.ShiftJIS.NewEncoder()

	buf := bytes.NewBuffer([]byte(text)) // Readerだからbuf入力
	tr := transform.NewReader(buf, jenc)
	return io.ReadAll(tr)
}
