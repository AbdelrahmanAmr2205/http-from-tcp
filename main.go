package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	f, err := os.Open("messages.txt")
	if err != nil {
		fmt.Printf("open file: %v", err)
	}

	buf := make([]byte, 8)
	for err != io.EOF {
		_, err = f.Read(buf)
		fmt.Printf("read: %s\n", buf)
	}
}
