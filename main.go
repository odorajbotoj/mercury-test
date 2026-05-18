package main

import (
	"bufio"
	"flag"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	ctrlPort := flag.String("C", "127.0.0.1:8300", "control port")
	dataPort := flag.String("D", "127.0.0.1:8301", "data port")
	flag.Parse()

	ctrlConn, err := net.Dial("tcp", *ctrlPort)
	if err != nil {
		log.Fatalf("failed to connect to control port: %v", err)
	}
	defer ctrlConn.Close()

	dataConn, err := net.Dial("tcp", *dataPort)
	if err != nil {
		log.Fatalf("failed to connect to data port: %v", err)
	}
	defer dataConn.Close()

	go func() {
		buf := [512]byte{}
		for {
			n, err := ctrlConn.Read(buf[:])
			if err != nil {
				log.Fatalf("failed to read from control port: %v", err)
			}
			log.Printf("read from control port:\n%s", strings.TrimRight(string(buf[:n]), "\r\n"))
		}
	}()
	go func() {
		buf := [512]byte{}
		for {
			n, err := dataConn.Read(buf[:])
			if err != nil {
				log.Fatalf("failed to read from data port: %v", err)
			}
			log.Printf("read from data port: (%d bytes)\n%s", n, string(buf[:n]))
		}
	}()

	log.Println("use '>' to write to control port.")
	log.Println("use '<' to write to data port.")

	inputReader := bufio.NewReader(os.Stdin)
	for {
		input, err := inputReader.ReadString('\n')
		if err != nil {
			log.Fatalf("failed to read user input: %v", err)
		}
		if len(input) == 0 {
			continue
		}
		switch input[0] {
		case '>':
			_, err = ctrlConn.Write([]byte(strings.TrimRight(input[1:], "\r\n") + "\r"))
			if err != nil {
				log.Fatalf("failed to write to control port: %v", err)
			}
		case '<':
			_, err = dataConn.Write([]byte(input[1:]))
			if err != nil {
				log.Fatalf("failed to write to data port: %v", err)
			}
		default:
			log.Printf("invalid input: %s", input)
		}
	}
}
