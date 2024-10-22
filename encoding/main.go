package main

// https://github.com/Kyash/platform-payout-console/pull/1518/files

import (
	"fmt"
)

// func customReader(text string) ([]byte, error) {
// 	jenc := japanese.ShiftJIS.NewEncoder()
// 	buf := bytes.NewBuffer([]byte(text)) // Readerだからbuf入力になる
// 	// strings.NewReader(text)でもいけそう
// 	tr := transform.NewReader(buf, jenc)
// 	reader := &safeReader{tr, buf}
// 	return io.ReadAll(reader)
// }

func main() {

	text := "今からSJISで表示できない文字がきます: \u00A0."

	// o, err := unsafe(text)
	// o, err := customWriter(text)
	// o, err := customReader(text)
	// o, err := customTransformer(text)
	// o, err := chainTransformer(text)
	// o, err := replacer(text)
	if err != nil {
		panic("SJIS変換失敗しました")
	}

	fmt.Printf("%s\n", o)

}
