package main

import "fmt"

func main() {
	bab01Pengenalan()
	bab02StrukturDasar()
	bab03TipeData()
	bab04Variabel()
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


// Bab #2: Struktur Dasar Program Golang
func bab02StrukturDasar() {
	fmt.Println("\n=== Bab 2: Struktur Dasar Program ===")

	// Komentar satu baris
	/*
		Komentar
		banyak baris
	*/

	// Print tanpa newline, dengan newline, dan terformat
	fmt.Print("Print tanpa baris baru. ")
	fmt.Println("Println menambah baris baru.")
	fmt.Printf("Printf terformat: %s berumur %d tahun\n", "Budi", 17)

	// Beberapa argumen pada Println dipisah spasi
	fmt.Println("Belajar", "Golang", "Dasar")
}





var versi = "1.0.0"

// Bab #4: Variabel
func bab04Variabel() {
	fmt.Println("\n=== Bab 4: Variabel ===")

	var nama string = "Golang"
	var umur int = 25
	var status bool // zero value: false
	var kota = "Jakarta" // type inference
	judul := "Belajar Golang"
	nilai := 90
	fmt.Println(nama, umur, status, kota, judul, nilai)

	var a, b, c int = 1, 2, 3
	x, y, z := "A", "B", "C"
	fmt.Println(a, b, c, x, y, z)

	var jumlah int = 10
	jumlah = 15
	fmt.Println("Jumlah:", jumlah)

	fmt.Println("Versi:", versi)
}