package main

import "fmt"

// Struct untuk menyimpan detail transaksi pemesanan tiket
type TransaksiTiket struct {
	KodeBooking string
	NamaPemesan string
	Kategori    string
	KodeKelas   byte
	Jumlah      int
	TotalBayar  float64
}

// Fungsi manual memvalidasi dan mengonversi string ke int (tanpa library strconv)
func parseIntManual(teks string) (int, bool) {
	if len(teks) == 0 {
		return 0, false
	}
	var hasil int = 0
	for i := 0; i < len(teks); i++ {
		var kar byte = teks[i]
		if kar >= '0' && kar <= '9' {
			hasil = hasil*10 + int(kar-'0')
		} else {
			return 0, false
		}
	}
	return hasil, true
}

// Fungsi manual memvalidasi dan mengonversi string ke float64 (tanpa library strconv)
func parseFloatManual(teks string) (float64, bool) {
	if len(teks) == 0 {
		return 0, false
	}
	var hasil float64 = 0.0
	var pecahan float64 = 0.1
	var sudahTitik bool = false
	var adaDigit bool = false

	for i := 0; i < len(teks); i++ {
		var kar byte = teks[i]
		if kar == '.' {
			if sudahTitik {
				return 0, false
			}
			sudahTitik = true
		} else if kar >= '0' && kar <= '9' {
			adaDigit = true
			digit := float64(kar - '0')
			if !sudahTitik {
				hasil = hasil*10 + digit
			} else {
				hasil = hasil + (digit * pecahan)
				pecahan = pecahan * 0.1
			}
		} else {
			return 0, false
		}
	}
	if !adaDigit {
		return 0, false
	}
	return hasil, true
}

// Fungsi manual membuat kode booking unik berdasarkan nomor urut transaksi
func buatKodeBooking(nomorUrut int, kodeKelas byte) string {
	puluhan := byte('0' + (nomorUrut/10)%10)
	satuan := byte('0' + (nomorUrut % 10))
	return "TKT-" + string(kodeKelas) + "-" + string(puluhan) + string(satuan)
}

func main() {
	// Array untuk menyimpan nama kelas, kode huruf, harga, dan sisa kuota
	var namaKelas = [3]string{"REG", "VIP", "VVIP"}
	var hurufKelas = [3]byte{'R', 'V', 'X'}
	var hargaKelas = [3]float64{100000.0, 250000.0, 500000.0}
	var kuotaKursi = [3]int{20, 10, 5}

	// Array of Struct untuk menampung riwayat transaksi
	var daftarRiwayat [50]TransaksiTiket
	var jumlahRiwayat int = 0

	var jawab string = "y"
	var pilihMenu string
	var rawInput string
	var valid bool

	for jawab == "y" || jawab == "Y" {
		fmt.Println("\n==============================================")
		fmt.Println("       SISTEM PEMESANAN TIKET KONSER 2026     ")
		fmt.Println("==============================================")
		fmt.Println("1. Lihat Daftar Kategori & Sisa Kuota Kursi")
		fmt.Println("2. Pesan Tiket Baru")
		fmt.Println("3. Lihat Riwayat Pemesanan Tiket")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu (1-4): ")
		fmt.Scan(&pilihMenu)

		switch pilihMenu {
		case "1":
			fmt.Println("\n--- DAFTAR KATEGORI TIKET ---")
			for i := 0; i < 3; i++ {
				fmt.Printf("%d. Kategori %-4s (Kode: %c) | Harga: Rp%.2f | Sisa Kuota: %d kursi\n",
					i+1, namaKelas[i], hurufKelas[i], hargaKelas[i], kuotaKursi[i])
			}

		case "2":
			var namaPemesan string
			var inputKategori string
			var idxKelas int = -1
			var jumlahTiket int
			var tanyaMember string
			var isMember bool

			fmt.Print("\nMasukkan nama pemesan (1 kata/tanpa spasi): ")
			fmt.Scan(&namaPemesan)

			// 1. Validasi Kategori Tiket & Ketersediaan Kuota
			valid = false
			for !valid {
				fmt.Print("Pilih kategori tiket (REG / VIP / VVIP): ")
				fmt.Scan(&inputKategori)

				if inputKategori == "REG" || inputKategori == "reg" {
					idxKelas = 0
				} else if inputKategori == "VIP" || inputKategori == "vip" {
					idxKelas = 1
				} else if inputKategori == "VVIP" || inputKategori == "vvip" {
					idxKelas = 2
				} else {
					idxKelas = -1
				}

				if idxKelas == -1 {
					fmt.Println("Error: Kategori tidak valid! Masukkan REG, VIP, atau VVIP.")
				} else if kuotaKursi[idxKelas] <= 0 {
					fmt.Printf("Error: Maaf, kuota kursi untuk kategori %s sudah habis! Pilih kategori lain.\n", namaKelas[idxKelas])
				} else {
					valid = true
				}
			}

			// 2. Validasi Jumlah Tiket (Integer Positif & Tidak Melebihi Kuota)
			valid = false
			for !valid {
				fmt.Printf("Masukkan jumlah tiket (Sisa kuota %s: %d): ", namaKelas[idxKelas], kuotaKursi[idxKelas])
				fmt.Scan(&rawInput)

				var cekInt bool
				jumlahTiket, cekInt = parseIntManual(rawInput)
				if !cekInt || jumlahTiket <= 0 {
					fmt.Println("Error: Jumlah tiket harus berupa bilangan bulat lebih dari 0!")
				} else if jumlahTiket > kuotaKursi[idxKelas] {
					fmt.Printf("Error: Jumlah pesanan (%d) melebihi sisa kuota yang tersedia (%d)!\n", jumlahTiket, kuotaKursi[idxKelas])
				} else {
					valid = true
				}
			}

			// 3. Input Status Member (Tipe Boolean)
			fmt.Print("Apakah pemesan memiliki kartu member untuk diskon 10%? (y/n): ")
			fmt.Scan(&tanyaMember)
			if tanyaMember == "y" || tanyaMember == "Y" {
				isMember = true
			} else {
				isMember = false
			}

			// 4. Kalkulasi Subtotal, Diskon, Pajak 11%, dan Total Akhir
			var subtotal float64 = hargaKelas[idxKelas] * float64(jumlahTiket)
			var diskon float64 = 0.0
			if isMember {
				diskon = subtotal * 0.10
			}
			var setelahDiskon float64 = subtotal - diskon
			var pajak float64 = setelahDiskon * 0.11
			var totalBayar float64 = setelahDiskon + pajak

			fmt.Println("\n--- RINCIAN PEMBAYARAN ---")
			fmt.Printf("Kategori      : %s (%d tiket x Rp%.2f)\n", namaKelas[idxKelas], jumlahTiket, hargaKelas[idxKelas])
			fmt.Printf("Subtotal      : Rp%.2f\n", subtotal)
			fmt.Printf("Diskon Member : -Rp%.2f\n", diskon)
			fmt.Printf("Pajak (11%%)   : +Rp%.2f\n", pajak)
			fmt.Printf("TOTAL TAGIHAN : Rp%.2f\n", totalBayar)

			// 5. Validasi Pembayaran (Float Valid & Uang Mencukupi)
			var uangBayar float64
			valid = false
			for !valid {
				fmt.Print("Masukkan nominal uang pembayaran: Rp")
				fmt.Scan(&rawInput)

				var cekFloat bool
				uangBayar, cekFloat = parseFloatManual(rawInput)
				if !cekFloat {
					fmt.Println("Error: Nominal pembayaran harus berupa angka yang valid!")
				} else if uangBayar < totalBayar {
					fmt.Printf("Error: Uang pembayaran kurang Rp%.2f dari total tagihan! Silakan masukkan ulang.\n", totalBayar-uangBayar)
				} else {
					valid = true
				}
			}

			// 6. Pembaruan Kuota, Cetak E-Tiket & Simpan Riwayat
			var kembalian float64 = uangBayar - totalBayar
			kuotaKursi[idxKelas] = kuotaKursi[idxKelas] - jumlahTiket

			kodeBaru := buatKodeBooking(jumlahRiwayat+1, hurufKelas[idxKelas])
			if jumlahRiwayat < 50 {
				daftarRiwayat[jumlahRiwayat] = TransaksiTiket{
					KodeBooking: kodeBaru,
					NamaPemesan: namaPemesan,
					Kategori:    namaKelas[idxKelas],
					KodeKelas:   hurufKelas[idxKelas],
					Jumlah:      jumlahTiket,
					TotalBayar:  totalBayar,
				}
				jumlahRiwayat++
			}

			fmt.Println("\n==============================================")
			fmt.Println("         E-TIKET & BUKTI PEMBAYARAN           ")
			fmt.Println("==============================================")
			fmt.Printf("Kode Booking  : %s\n", kodeBaru)
			fmt.Printf("Nama Pemesan  : %s\n", namaPemesan)
			fmt.Printf("Kelas / Jml   : %s (%d Tiket)\n", namaKelas[idxKelas], jumlahTiket)
			fmt.Printf("Total Dibayar : Rp%.2f\n", totalBayar)
			fmt.Printf("Uang Tunai    : Rp%.2f\n", uangBayar)
			fmt.Printf("Kembalian     : Rp%.2f\n", kembalian)
			fmt.Println("Status        : LUNAS")
			fmt.Println("==============================================")

		case "3":
			fmt.Println("\n--- RIWAYAT PEMESANAN TIKET ---")
			if jumlahRiwayat == 0 {
				fmt.Println("Belum ada transaksi pemesanan tiket.")
			} else {
				for i := 0; i < jumlahRiwayat; i++ {
					t := daftarRiwayat[i]
					fmt.Printf("%d. [%s] %s - Kelas %s (%d tiket) | Total: Rp%.2f\n",
						i+1, t.KodeBooking, t.NamaPemesan, t.Kategori, t.Jumlah, t.TotalBayar)
				}
			}

		case "4":
			jawab = "n"

		default:
			fmt.Println("Error: Pilihan menu tidak valid! Pilih angka 1 sampai 4.")
		}

		if pilihMenu != "4" {
			fmt.Print("\nKembali ke menu utama? (y/n): ")
			fmt.Scan(&jawab)
		}
	}

	fmt.Println("Terima kasih telah menggunakan Sistem Pemesanan Tiket.")
}
