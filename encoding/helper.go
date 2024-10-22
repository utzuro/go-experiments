package main

import "golang.org/x/text/encoding/japanese"

func isValidSJIS(r rune) bool {
	encoder := japanese.ShiftJIS.NewEncoder()
	buf := make([]byte, 10)
	src := []byte(string(r))

	_, _, err := encoder.Transform(buf, src, true)
	return err == nil
}
