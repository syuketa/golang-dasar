package main

import "fmt"

func main() {
	bab01Pengenalan()
	bab03TipeData()
}

// Bab #1: Pengenalan & Instalasi Golang
func bab01Pengenalan() {
	fmt.Println("=== Bab 1: Pengenalan & Instalasi ===")
	fmt.Println("Hello, Go!")
}

// Bab #3: Tipe Data Dasar
func bab03TipeData() {
	fmt.Println("\n=== Bab 3: Tipe Data Dasar ===")

	// Number: integer dan float
	var usia int = 25
	var tinggi float32 = 175.5
	fmt.Println("Usia:", usia)
	fmt.Println("Tinggi:", tinggi)

	// String (termasuk multi-baris dengan backtick)
	var nama string = "Golang"
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`
	fmt.Println("Nama:", nama)
	fmt.Println(pesan)

	// Boolean
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// Short declaration
	bahasa := "Belajar Golang"
	umur := 20
	lulus := true
	fmt.Println(bahasa, umur, lulus)

	// Zero value
	var angka int
	var desimal float64
	var benar bool
	var teks string
	fmt.Printf("Zero value -> int: %d, float: %v, bool: %t, string: %q\n", angka, desimal, benar, teks)

	// Konversi tipe data (eksplisit)
	var x int = 10
	var y float64 = float64(x)
	fmt.Printf("Konversi: x=%d (int) -> y=%.1f (float64)\n", x, y)
}