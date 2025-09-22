package main

import (
	"fmt"
	"io/ioutil"
	"sort"
)

// HitungKarakter membaca file dan menghitung kemunculan setiap karakter
func HitungKarakter(filename string) (map[rune]int, error) {
	// Baca isi file
	content, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca file %s: %v", filename, err)
	}

	// Inisialisasi map untuk menyimpan hitungan karakter
	karakterCount := make(map[rune]int)

	// Hitung setiap karakter dalam file
	for _, char := range string(content) {
		karakterCount[char]++
	}

	return karakterCount, nil
}

// TampilkanStatistik menampilkan statistik karakter dalam format yang diminta
func TampilkanStatistik(filename string, karakterCount map[rune]int) {
	fmt.Printf("Nama file: %s\n", filename)
	fmt.Println("Statistik huruf:")
	fmt.Println("------------")

	// Buat slice untuk menyimpan semua karakter yang ada
	var karakter []rune
	for char := range karakterCount {
		karakter = append(karakter, char)
	}

	// Urutkan karakter berdasarkan ASCII value
	sort.Slice(karakter, func(i, j int) bool {
		return karakter[i] < karakter[j]
	})

	// Tampilkan statistik untuk setiap karakter
	for _, char := range karakter {
		fmt.Printf("%c: %d\n", char, karakterCount[char])
	}

	fmt.Println("------------")
}
