package main

import (
	"bytes"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

func chainTransformer(text string) ([]byte, error) {
	jenc := transform.Chain(
		&chainedTransformer{},
		japanese.ShiftJIS.NewEncoder(),
	)

	buf := bytes.NewBuffer([]byte(text))
	tr := transform.NewReader(buf, jenc)
	return io.ReadAll(tr)
}

type chainedTransformer struct{}

func (t *chainedTransformer) Transform(dst, src []byte, atEOF bool) (nDst, nSrc int, err error) {

	for nSrc < len(src) {
		r, size := utf8.DecodeRune(src[nSrc:])
		if r == utf8.RuneError && (!atEOF || size == 1) {
			err = transform.ErrShortSrc
			return
		}

		if !isValidSJIS(r) {
			r = '?'
		}

		if nDst+utf8.RuneLen(r) > len(dst) {
			err = transform.ErrShortDst
			return
		}

		n := utf8.EncodeRune(dst[nDst:], r)
		nDst += n
		nSrc += size
	}

	return nDst, nSrc, nil
}

func (t *chainedTransformer) Reset() {}
