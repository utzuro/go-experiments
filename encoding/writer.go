package main

import (
	"bytes"
	"fmt"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func customWriter(text string) ([]byte, error) {
	buf := new(bytes.Buffer) // WriterだからBuf出力になる
	writer := &safeWriter{
		w: buf,
		t: japanese.ShiftJIS.NewEncoder(),
	}
	_, err := io.WriteString(writer, text)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type safeWriter struct {
	w io.Writer
	t transform.Transformer
}

func (sw *safeWriter) Write(data []byte) (int, error) {
	var totalWritten int
	src := data

	for len(src) > 0 {
		dst := make([]byte, 1024)

		nDst, nSrc, err := sw.t.Transform(dst, src, true)
		fmt.Printf("Read: %d, Transformed: %d, error: %v", nSrc, nDst, err)
		if err != nil {
			if err == transform.ErrShortDst {
				panic("buffer is too small")
			}
			if err.Error() == "encoding: rune not supported by encoding." {
				_, size := utf8.DecodeRune(src)
				_, err := sw.w.Write([]byte{'?'})
				if err != nil {
					return totalWritten, err
				}
				totalWritten += size
				src = src[size:]
				sw.t.Reset()
				continue
			}
			return totalWritten, err
		}

		if nDst > 0 {
			n, err := sw.w.Write(dst[:nDst])
			if err != nil {
				return totalWritten, err
			}
			totalWritten += n
		}
		src = src[nSrc:]
	}

	return totalWritten, nil
}
