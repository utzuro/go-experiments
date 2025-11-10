package main

import (
	"crypto/md5"
	"fmt"
)

func main() {
	data := []byte("Hello, World!")
	sum := md5.Sum(data)
	fmt.Printf("MD5: %x\n", sum)

	// In case we would have to use the Write method (for example, if we were processing data in chunks)
	data2 := []byte("Hello, World!")
	md5Hash := md5.New()
	_, err := md5Hash.Write(data2)
	if err != nil {
		fmt.Println("Error writing data to hash:", err)
		return
	}

	sum2 := md5Hash.Sum(nil)
	fmt.Printf("MD5 (using Write): %x\n", sum2)
}
