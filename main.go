package main

import (
	"log"
)

func main() {
	// Path ke file input
	filename := "input/teks.txt"

	// Hitung karakter dalam file
	karakterCount, err := HitungKarakter(filename)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// Tampilkan statistik
	TampilkanStatistik(filename, karakterCount)
}
