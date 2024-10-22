package main

import (
	"bytes"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func customTransformer(text string) ([]byte, error) {

	jenc := japanese.ShiftJIS.NewEncoder()

	buf := bytes.NewBuffer([]byte(text)) // Readerだからbuf入力
	tr := transform.NewReader(
		buf,
		&safeTransformer{jenc},
	)
	return io.ReadAll(tr)
}

type safeTransformer struct {
	tr transform.Transformer
}

func (t *safeTransformer) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {

	for nSrc < len(src) {
		r, size := utf8.DecodeRune(src[nSrc:])
		if r == utf8.RuneError && (!atEOF || size == 1) {
			err = transform.ErrShortSrc
			return
		}

		// try to encode into ShiftJIS and replace with '?' if it fails
		buf := make([]byte, 10)
		tmp := src[nSrc:]
		_, _, err = t.tr.Transform(buf, tmp, true)
		if err == transform.ErrShortDst {
			panic("buffer is too small")
		}
		if err.Error() == "encoding: rune not supported by encoding." {
			r = '?'
			if nDst+utf8.RuneLen(r) > len(dst) {
				err = transform.ErrShortDst
				return
			}
			buf = make([]byte, 10)
			if err != nil {
				panic("nigero!")
			}
		}

		if err != nil {
			return 0, 0, err
		}

		copy(dst[nDst:], buf)
		nDst += len(buf)
		nSrc += size
	}

	return nDst, nSrc, nil
}

func (t *safeTransformer) Reset() {}
