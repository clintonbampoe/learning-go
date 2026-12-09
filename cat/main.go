package main

import (
	"io"
	"log"
	"os"
)

func getFile(name string) (*os.File, func(), error) {
	file, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
		return nil, nil, err
	}

	return file, func() {
		file.Close()
	}, err
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("no arguments specified")
	}

	file, closer, err := getFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer closer()

	data := make([]byte, 2048)
	for {
		bytesRead, err := file.Read(data)
		os.Stdout.Write(data[:bytesRead])
		if err != nil {
			if err != io.EOF {
				log.Fatal(err)
			}
			continue
		}
	}
}
