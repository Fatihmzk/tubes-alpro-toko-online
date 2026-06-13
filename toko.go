package main

import "fmt"

const NMAX = 100

type Barang struct {
	ID       int
	Nama     string
	Harga    int
	Stok     int
	Approved bool
}

var data [NMAX]Barang

func inputBarang(n *int) {
	fmt.Print("Jumlah barang awal : ")
	fmt.Scan(n)

	for i := 0; i < *n; i++ {

		fmt.Println("\nBarang", i+1)

		fmt.Print("ID      : ")
		fmt.Scan(&data[i].ID)

		fmt.Print("Nama    : ")
		fmt.Scan(&data[i].Nama)

		fmt.Print("Harga   : ")
		fmt.Scan(&data[i].Harga)

		fmt.Print("Stok    : ")
		fmt.Scan(&data[i].Stok)

		data[i].Approved = false
	}
}

func tambahBarang(n *int) {

	if *n >= NMAX {
		fmt.Println("Data penuh")
		return
	}

	fmt.Println("\n=== TAMBAH BARANG ===")

	fmt.Print("ID      : ")
	fmt.Scan(&data[*n].ID)

	fmt.Print("Nama    : ")
	fmt.Scan(&data[*n].Nama)

	fmt.Print("Harga   : ")
	fmt.Scan(&data[*n].Harga)

	fmt.Print("Stok    : ")
	fmt.Scan(&data[*n].Stok)

	data[*n].Approved = false

	*n++

	fmt.Println("Barang berhasil ditambah")
}

func sequentialSearch(n int, id int) int {

	for i := 0; i < n; i++ {

		if data[i].ID == id {
			return i
		}
	}

	return -1
}

func editBarang(n int) {

	var id int

	fmt.Print("Masukkan ID : ")
	fmt.Scan(&id)

	idx := sequentialSearch(n, id)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}

	fmt.Print("Nama Baru  : ")
	fmt.Scan(&data[idx].Nama)

	fmt.Print("Harga Baru : ")
	fmt.Scan(&data[idx].Harga)

	fmt.Print("Stok Baru  : ")
	fmt.Scan(&data[idx].Stok)

	fmt.Println("Data berhasil diubah")
}

func hapusBarang(n *int) {

	var id int

	fmt.Print("Masukkan ID : ")
	fmt.Scan(&id)

	idx := sequentialSearch(*n, id)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}

	for i := idx; i < *n-1; i++ {
		data[i] = data[i+1]
	}

	*n--

	fmt.Println("Data berhasil dihapus")
}

func selectionSortHargaDesc(n int) {

	var idx int
	var temp Barang

	for pass := 0; pass < n-1; pass++ {

		idx = pass

		for i := pass + 1; i < n; i++ {

			if data[i].Harga > data[idx].Harga {
				idx = i
			}
		}

		temp = data[pass]
		data[pass] = data[idx]
		data[idx] = temp
	}
}

func tampilBarang(n int) {

	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	selectionSortHargaDesc(n)

	fmt.Println("\n=== DAFTAR BARANG ===")

	for i := 0; i < n; i++ {

		fmt.Println(
			"ID:", data[i].ID,
			"Nama:", data[i].Nama,
			"Harga:", data[i].Harga,
			"Stok:", data[i].Stok,
			"Approved:", data[i].Approved,
		)
	}
}

func cariBarang(n int) {

	var id int

	fmt.Print("Masukkan ID : ")
	fmt.Scan(&id)

	idx := sequentialSearch(n, id)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}

	fmt.Println("\n=== DATA DITEMUKAN ===")
	fmt.Println("ID       :", data[idx].ID)
	fmt.Println("Nama     :", data[idx].Nama)
	fmt.Println("Harga    :", data[idx].Harga)
	fmt.Println("Stok     :", data[idx].Stok)
	fmt.Println("Approved :", data[idx].Approved)
}

func insertionSortID(n int) {

	var temp Barang
	var i int

	for pass := 1; pass < n; pass++ {

		temp = data[pass]
		i = pass

		for i > 0 && data[i-1].ID > temp.ID {

			data[i] = data[i-1]
			i--
		}

		data[i] = temp
	}
}

func binarySearchID(n int, id int) int {

	low := 0
	high := n - 1

	for low <= high {

		mid := (low + high) / 2

		if data[mid].ID == id {
			return mid
		} else if id < data[mid].ID {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return -1
}

func approveBarang(n int) {

	var id int
	var status bool

	insertionSortID(n)

	fmt.Print("Masukkan ID : ")
	fmt.Scan(&id)

	idx := binarySearchID(n, id)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}

	fmt.Print("Approve (true/false) : ")
	fmt.Scan(&status)

	data[idx].Approved = status

	fmt.Println("Status berhasil diubah")
}

func transaksi(n int) {

	var approved [NMAX]Barang
	var m int
	var total int

	for i := 0; i < n; i++ {

		if data[i].Approved {

			approved[m] = data[i]

			total += data[i].Harga * data[i].Stok

			m++
		}
	}

	if m == 0 {
		fmt.Println("Tidak ada barang approved")
		return
	}

	var temp Barang
	var i int

	for pass := 1; pass < m; pass++ {

		temp = approved[pass]
		i = pass

		for i > 0 && approved[i-1].Harga > temp.Harga {

			approved[i] = approved[i-1]
			i--
		}

		approved[i] = temp
	}

	fmt.Println("\n=== BARANG APPROVED ===")

	for i = 0; i < m; i++ {

		fmt.Println(
			"ID:", approved[i].ID,
			"Nama:", approved[i].Nama,
			"Harga:", approved[i].Harga,
			"Stok:", approved[i].Stok,
		)
	}

	fmt.Println("\nTotal Transaksi =", total)
}

func main() {

	var n int
	var pilih int

	inputBarang(&n)

	pilih = -1

	for pilih != 0 {

		fmt.Println("\n===== MENU =====")
		fmt.Println("1. Tambah Barang")
		fmt.Println("2. Edit Barang")
		fmt.Println("3. Hapus Barang")
		fmt.Println("4. Tampilkan Barang")
		fmt.Println("5. Cari Barang")
		fmt.Println("6. Approve Barang")
		fmt.Println("7. Transaksi")
		fmt.Println("0. Keluar")

		fmt.Print("Pilih : ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahBarang(&n)
		} else if pilih == 2 {
			editBarang(n)
		} else if pilih == 3 {
			hapusBarang(&n)
		} else if pilih == 4 {
			tampilBarang(n)
		} else if pilih == 5 {
			cariBarang(n)
		} else if pilih == 6 {
			approveBarang(n)
		} else if pilih == 7 {
			transaksi(n)
		} else if pilih == 0 {
			fmt.Println("Program selesai")
		} else {
			fmt.Println("Menu tidak tersedia")
		}
	}
}
