package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const inputFilePath = "messages.txt"

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)

	go func() {
		buf := make([]byte, 8)
		var currentLineContents string
		for {
			n, err := f.Read(buf)
			if n > 0 {
				currentLineContents = currentLineContents + string(buf[:n])
				parts := strings.Split(currentLineContents, "\n")
				for i := 0; i < len(parts)-1; i++ {
					ch <- parts[i]
				}
				currentLineContents = parts[len(parts)-1]
			}

			if err != nil {
				if errors.Is(err, io.EOF) {
					if currentLineContents != "" {
						ch <- currentLineContents
						currentLineContents = ""
					}
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				break
			}

		}
		close(ch)
		f.Close()
	}()

	return ch
}

func main() {
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatalf("could not open %s: %s\n", inputFilePath, err)
	}
	ch := getLinesChannel(f)

	for line := range ch {
		fmt.Printf("read: %s\n", line)
	}

}
