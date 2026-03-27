package tests

import (
	"LogSolver/internal"
	"testing"
)

func BenchmarkReadLastLine(b *testing.B) {

	const filename = "../cmd/app.log"
	logReader, _ := internal.NewLogReader(filename)

	for i := 0; i < b.N; i++ {
		lastSize := int64(0)
		_, err := internal.ReadLastLine(logReader, &lastSize)
		if err != nil {
			b.Fatal(err)
		}

	}
}
