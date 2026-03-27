package internal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"time"
)

type LogReader struct {
	file     *os.File
	lastSize int64
}

func NewLogReader(fname string) (*LogReader, error) {
	file, err := os.Open(fname)
	if err != nil {
		return nil, err
	}

	fi, err := file.Stat()
	if err != nil {
		return nil, err
	}

	return &LogReader{
		file:     file,
		lastSize: fi.Size(),
	}, nil

}

func (lr *LogReader) WatchLog(out chan<- string) error {

	lastSize := lr.lastSize

	for {
		line, er := ReadLastLine(lr, &lastSize)
		if er != nil {
			time.Sleep(1500 * time.Millisecond)
			continue
		}
		out <- line

	}
}

func ReadLastLine(lr *LogReader, lastSize *int64) (string, error) {

	fi, err := lr.file.Stat()
	if err != nil {
		return "", err
	}

	currentSize := fi.Size()
	if currentSize <= *lastSize {
		return "", nil
	}

	// Se positionner à la dernière position connue
	_, err = lr.file.Seek(*lastSize, io.SeekStart)
	if err != nil {
		return "", err
	}

	scanner := bufio.NewScanner(lr.file)
	var newLine string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		newLine = line
		fmt.Println("Nouvelle ligne :", line)
	}

	if err = scanner.Err(); err != nil {
		return "", err
	}

	*lastSize = currentSize

	return newLine, nil
}
