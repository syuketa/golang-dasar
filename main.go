package main

import "fmt"

func main() {
	bab01Pengenalan()
	bab02StrukturDasar()
	bab03TipeData()
	bab04Variabel()
	bab05Konstanta()
	bab06Operator()
	bab07ControlFlow()
	bab08Function()
	bab09Pointer()
	bab10ArraySliceMap()
	bab11Struct()
	bab12Method()
	bab13Interface()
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


// Bab #5: Konstanta
func bab05Konstanta() {
	fmt.Println("\n=== Bab 5: Konstanta ===")

	const phi = 3.14
	const aplikasi = "Belajar Golang"
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)

	const angka = 10 // Tipe akan disesuaikan saat digunakan
	const umur int = 25
	var desimal float64 = angka // angka dipakai sebagai float64
	fmt.Println("Angka:", angka, "| sebagai float64:", desimal)
	fmt.Println("Umur:", umur)

	const (
		satu = 1
		dua  = 2
		tiga = 3
	)
	fmt.Println("Grup:", satu, dua, tiga)

	const (
		A = iota // 0
		B        // 1
		C        // 2
	)
	fmt.Println("iota:", A, B, C)
}




// Bab #6: Operator
func bab06Operator() {
	fmt.Println("\n=== Bab 6: Operator ===")

	// Operator aritmatika
	a := 10
	b := 3
	fmt.Println("a + b =", a+b) // Output: 13
	fmt.Println("a % b =", a%b) // Output: 1

	// Operator perbandingan
	x := 5
	y := 7
	fmt.Println("x < y  =", x < y)   // true
	fmt.Println("x == y =", x == y)  // false

	// Operator logika
	benar := true
	salah := false
	fmt.Println("benar && salah =", benar && salah) // false
	fmt.Println("benar || salah =", benar || salah) // true
	fmt.Println("!benar =", !benar)                 // false
}




// Bab #7: Control Flow (if, switch, loop)
func bab07ControlFlow() {
	fmt.Println("\n=== Bab 7: Control Flow ===")

	// if, else if, else
	nilai := 85
	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// switch
	hari := "Senin"
	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// for klasik
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// for tanpa kondisi (infinite loop) dihentikan dengan break
	for {
		fmt.Println("Terus jalan...")
		break // keluar dari loop
	}

	// for range pada slice
	angka := []int{1, 2, 3, 4}
	for index, value := range angka {
		fmt.Println(index, value)
	}

	// abaikan index dengan _
	for _, value := range angka {
		fmt.Println(value)
	}
}






// Bab #8: Function
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

// Penulisan lengkap: func tambah(a int, b int)
// Penulisan singkat (tipe sama): func tambah(a, b int)
func tambah(a, b int) {
	fmt.Println("Hasil:", a+b)
}

func kali(a, b int) int {
	return a * b
}

// Multiple return value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// Named return value
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func bab08Function() {
	fmt.Println("\n=== Bab 8: Function ===")

	// Tanpa parameter dan tanpa return
	sapa()

	// Dengan parameter
	halo("Golang")
	tambah(3, 4)

	// Dengan return value
	hasil := kali(3, 4)
	fmt.Println(hasil) // Output: 12

	// Multiple return value
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	// Named return value
	fmt.Println("Bagi:", bagi(10, 2))

	// Fungsi sebagai nilai (disimpan dalam variabel)
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}





// Bab #9: Pointer
func ubahTanpaPointer(x int) {
	x = 100 // hanya mengubah salinan
}

func ubahDenganPointer(x *int) {
	*x = 100 // mengubah nilai asli lewat alamat memori
}

func bab09Pointer() {
	fmt.Println("\n=== Bab 9: Pointer ===")

	// Alamat (&) dan nilai (*) pointer
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	// Tanpa pointer: nilai tidak berubah
	a := 10
	ubahTanpaPointer(a)
	fmt.Println("Tanpa pointer:", a) // Tetap 10

	// Dengan pointer: nilai berubah
	ubahDenganPointer(&a)
	fmt.Println("Dengan pointer:", a) // Jadi 100

	// Membuat pointer dengan new
	angkaBaru := new(int)
	*angkaBaru = 50
	fmt.Println("Pointer new:", *angkaBaru) // Output: 50
}








// Bab #10: Array, Slice, dan Map
func bab10ArraySliceMap() {
	fmt.Println("\n=== Bab 10: Array, Slice, dan Map ===")

	// Array: ukuran tetap, diisi per indeks
	var angka [3]int
	angka[0] = 10
	angka[1] = 20
	angka[2] = 30
	fmt.Println("Array (var):", angka)

	// Array dengan nilai langsung
	angkaLiteral := [3]int{10, 20, 30}
	fmt.Println(angkaLiteral[1]) // Output: 20

	// Slice: ukuran dinamis
	angkaSlice := []int{10, 20, 30}
	fmt.Println(angkaSlice[0]) // Output: 10
	angkaSlice = append(angkaSlice, 40)
	fmt.Println(angkaSlice) // [10 20 30 40]

	// Slicing dari array
	arr := [5]int{1, 2, 3, 4, 5}
	potongan := arr[1:4] // Ambil elemen ke-1 sampai sebelum ke-4
	fmt.Println(potongan) // [2 3 4]

	// Map: pasangan key-value
	nilai := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}
	fmt.Println(nilai["Andi"]) // Output: 90

	nilai["Citra"] = 88
	delete(nilai, "Budi")
	fmt.Println("Map:", nilai)

	// Cek apakah key ada
	val, ok := nilai["Dina"]
	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan")
	}
}





// Bab #11: Struct
type Mahasiswa struct {
	Nama  string
	Umur  int
	Aktif bool
}

type Alamat struct {
	Kota  string
	Jalan string
}

// Struct bersarang (nested struct)
type MahasiswaAlamat struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

// Pointer ke struct agar nilai aslinya bisa diubah
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func bab11Struct() {
	fmt.Println("\n=== Bab 11: Struct ===")

	// Mengisi field satu per satu
	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true
	fmt.Println(mhs1)

	// Inisialisasi langsung dengan nama field
	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)

	// Struct bersarang
	mhs3 := MahasiswaAlamat{
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}
	fmt.Println(mhs3.Alamat.Kota) // Output: Bandung

	// Struct dan pointer
	m := Mahasiswa{Nama: "Doni", Umur: 20}
	ubahUmur(&m)
	fmt.Println(m.Umur) // Output: 25
}






// Bab #12: Method
// Bentuk umum: func (r ReceiverType) namaMethod() { ... }
// Tipe Mahasiswa sudah dideklarasikan pada bab #11.

func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// Value receiver: yang diubah hanya salinan, nilai asli tidak berubah
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// Pointer receiver: mengubah nilai asli
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func bab12Method() {
	fmt.Println("\n=== Bab 12: Method ===")

	// Memanggil method
	mhs := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs.Perkenalan()

	// Method dengan parameter dan return value
	fmt.Println("Tahun lahir:", mhs.TahunLahir(2026))

	// Value receiver vs pointer receiver
	mhs2 := Mahasiswa{Nama: "Rudi", Umur: 22}
	mhs2.UbahNamaBaru("Santi")
	fmt.Println("Value receiver:", mhs2.Nama) // Tetap Rudi

	mhs2.UbahNama("Santi")
	fmt.Println("Pointer receiver:", mhs2.Nama) // Output: Santi
}









// Bab #13: Interface
type BisaBerjalan interface {
	Jalan()
}

type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// Menerima tipe apa pun yang mengimplementasikan BisaBerjalan
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// interface{} (empty interface) bisa menampung tipe data apa saja
func CetakData(data interface{}) {
	fmt.Println(data)
}

func bab13Interface() {
	fmt.Println("\n=== Bab 13: Interface ===")

	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)

	// Empty interface menerima berbagai tipe
	CetakData("Belajar Golang")
	CetakData(2026)
	CetakData(true)
}