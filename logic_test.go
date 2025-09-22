package main

import (
	"os"
	"testing"
)

func TestHitungKarakter(t *testing.T) {
	// Buat file test sementara
	testContent := "Hello World! 123"
	testFile := "test_input.txt"
	
	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Gagal membuat file test: %v", err)
	}
	defer os.Remove(testFile) // Hapus file test setelah selesai

	// Test fungsi HitungKarakter
	result, err := HitungKarakter(testFile)
	if err != nil {
		t.Fatalf("HitungKarakter() error = %v", err)
	}

	// Test karakter yang diharapkan
	expected := map[rune]int{
		'H': 1, 'e': 1, 'l': 3, 'o': 2, ' ': 1, 'W': 1, 'r': 1, 'd': 1, '!': 1, '1': 1, '2': 1, '3': 1,
	}

	for char, expectedCount := range expected {
		if result[char] != expectedCount {
			t.Errorf("HitungKarakter() untuk karakter '%c' = %d, expected %d", char, result[char], expectedCount)
		}
	}

	// Test karakter yang tidak ada
	if result['X'] != 0 {
		t.Errorf("HitungKarakter() untuk karakter 'X' = %d, expected 0", result['X'])
	}
}

func TestHitungKarakter_FileTidakAda(t *testing.T) {
	// Test dengan file yang tidak ada
	_, err := HitungKarakter("file_tidak_ada.txt")
	if err == nil {
		t.Error("HitungKarakter() expected error untuk file yang tidak ada, got nil")
	}
}

func TestHitungKarakter_FileKosong(t *testing.T) {
	// Buat file kosong
	emptyFile := "empty_test.txt"
	err := os.WriteFile(emptyFile, []byte(""), 0644)
	if err != nil {
		t.Fatalf("Gagal membuat file kosong: %v", err)
	}
	defer os.Remove(emptyFile)

	result, err := HitungKarakter(emptyFile)
	if err != nil {
		t.Fatalf("HitungKarakter() error = %v", err)
	}

	// File kosong seharusnya menghasilkan map kosong
	if len(result) != 0 {
		t.Errorf("HitungKarakter() untuk file kosong = %d karakter, expected 0", len(result))
	}
}

func TestHitungKarakter_KarakterKhusus(t *testing.T) {
	// Test dengan karakter khusus
	specialContent := "!@#$%^&*()_+-=[]{}|;':\",./<>?"
	specialFile := "special_test.txt"
	
	err := os.WriteFile(specialFile, []byte(specialContent), 0644)
	if err != nil {
		t.Fatalf("Gagal membuat file special: %v", err)
	}
	defer os.Remove(specialFile)

	result, err := HitungKarakter(specialFile)
	if err != nil {
		t.Fatalf("HitungKarakter() error = %v", err)
	}

	// Test beberapa karakter khusus
	expectedSpecial := map[rune]int{
		'!': 1, '@': 1, '#': 1, '$': 1, '%': 1, '^': 1, '&': 1, '*': 1, '(': 1, ')': 1,
		'_': 1, '+': 1, '-': 1, '=': 1, '[': 1, ']': 1, '{': 1, '}': 1, '|': 1, ';': 1,
		':': 1, '\'': 1, '"': 1, ',': 1, '.': 1, '/': 1, '<': 1, '>': 1, '?': 1,
	}

	for char, expectedCount := range expectedSpecial {
		if result[char] != expectedCount {
			t.Errorf("HitungKarakter() untuk karakter '%c' = %d, expected %d", char, result[char], expectedCount)
		}
	}
}
