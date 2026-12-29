package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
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

func handleConnection(conn net.Conn) {
	ch := getLinesChannel(conn)
	for line := range ch {
		fmt.Println(line)
	}
	fmt.Printf("conncetion to %s is closed\n", conn.RemoteAddr().String())
}

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:42069")
	if err != nil {
		log.Fatalf("could not open a listener on %s: %s\n", listener.Addr().String(), err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("couldn't accept connection: %s", err)
		}
		fmt.Println("connection accepted from", conn.RemoteAddr().String())
		handleConnection(conn)
	}
}
