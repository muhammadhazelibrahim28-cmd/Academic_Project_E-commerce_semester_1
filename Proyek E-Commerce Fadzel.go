package main

import ("fmt"
		"strings"
)

func main() {
	var category string
	var product string
	var harga int = 0
	var harga_total int = 0
	var daftar string = ""
	var ongkir string
	var harga_ongkir int
	var harga_voucher int
	var harga_total_akhir int = 0
	var jumlah int

	fmt.Println("Fadzel E-Commerce")
	fmt.Println("========================")

	for {
		fmt.Println("Kategori")
		fmt.Println("Makanan | Style | Skincare")
		fmt.Println("========================")

		fmt.Print("Pilih Kategori (ketik bayar jika sudah): ")
		fmt.Scan(&category)
		category = strings.ToLower(category)
		if category == "bayar" {
			break
		} else if category == "makanan" {
			fmt.Println("===========================")
			fmt.Println("Daftar Produk Kategori Makanan")
			fmt.Println("===========================")
			fmt.Println("1. Kopi      : Rp34.000")
			fmt.Println("2. Cokelat   : Rp25.000")
			fmt.Println("3. Yoghurt   : Rp27.000")

			for {
				fmt.Print("Pilih Produk (ketik selesai untuk ganti kategori): ")
				fmt.Scan(&product)
				if product == "selesai" {
					break

				} else if product == "kopi" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 34000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Kopi x%d : Rp%d\n", jumlah, harga)
					fmt.Println("Harga Kopi: Rp", harga, "x",jumlah)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else if product == "cokelat" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							fmt.Println("Masukkan Hanya Angka")
							var buang string
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 25000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Cokelat x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Cokelat: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else if product == "yoghurt" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 27000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Yoghurt x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Yoghurt: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else {
					fmt.Println("Produk Tidak Tersedia")
				}
			}
		} else if category == "style" {
			fmt.Println("=====================================")
			fmt.Println("Daftar Produk Category Style Tersedia")
			fmt.Println("=====================================")
			fmt.Println("1. Topi      : Rp120.000")
			fmt.Println("2. Kaos      : Rp145.000")
			fmt.Println("3. Sepatu    : Rp630.000")

			for {
				fmt.Print("Pilih Produk (ketik selesai untuk ganti kategori): ")
				fmt.Scan(&product)
				if product == "selesai" {
					break

				} else if product == "topi" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 120000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Topi x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Topi: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else if product == "kaos" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 145000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Kaos x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Kaos: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else if product == "sepatu" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 630000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Sepatu x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Sepatu: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else {
					fmt.Println("Produk Tidak Tersedia")
				}
			}
		} else if category == "skincare" {
			fmt.Println("========================================")
			fmt.Println("Daftar Produk Category Skincare Tersedia")
			fmt.Println("========================================")
			fmt.Println("1. Facewash    : Rp73.000")
			fmt.Println("2. Moisturizer : Rp63.000")
			fmt.Println("3. Sunscreen   : Rp54.000")
	
			for {
				fmt.Print("Pilih Produk (ketik selesai untuk ganti kategori): ")
				fmt.Scan(&product)
				if product == "selesai" {
					break

				} else if product == "facewash" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 73000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Facewash x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Facewash: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else if product == "moisturizer" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 63000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Moisturizer x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Moisturizer: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else if product == "sunscreen" {
					for {
						fmt.Print("Jumlah (Isi Hanya Angka): ")
						_, err := fmt.Scan(&jumlah)
						if err != nil {
							var buang string
							fmt.Println("Masukkan Hanya Angka")
							fmt.Scanln(&buang)
							continue
						}
						if 0 < jumlah && jumlah <= 50 {
							break
						} else {
							fmt.Println("Maaf Stok Tidak Tersedia Silahkan Isi kembali")
						}
					}
					harga = 54000
					harga_total += harga * jumlah
					daftar += fmt.Sprintf("Sunscreen x%d : Rp%d\n", jumlah, harga, "x",jumlah)
					fmt.Println("Harga Sunscreen: Rp", harga)
					fmt.Println("Total Pesanan: Rp", harga_total)

				} else {
					fmt.Println("Produk Tidak Tersedia")
				}
			}
		} else {
			fmt.Println("Kategori Tidak Tersedia")
		}
	}

	fmt.Println()
	fmt.Println("Daftar Produk yang Dipilih")
	if daftar == "" {
		fmt.Println("(belum ada produk dipilih)")
	} else {
		fmt.Print(daftar)
	}
	fmt.Println("Total Pesanan: Rp", harga_total)
    fmt.Println()
	fmt.Println("Tersedia Vocher")
	fmt.Println("1. Voucher Diskon 35% (Pembelian diatas Rp150.000)")
	fmt.Println("2. Voucher Gratis Ongkir Reguler")
	fmt.Println("3. Voucher Ongkir Instant 30%\n")

	fmt.Println("Ongkir Tersedia")
	fmt.Println("1. Reguler 2-3 hari        : Rp4.000")
	fmt.Println("2. sameday sampai hari ini : Rp15.000")
	fmt.Println("3. Instant 1-3 Jam         : Rp30.000\n")
	fmt.Println("Pilih Ongkir yang Tersedia: ")

	for {
		fmt.Scan(&ongkir)
		ongkir = strings.ToLower(ongkir)
		if ongkir == "reguler" || ongkir == "sameday" || ongkir == "instant" {
			break
		} else {
			fmt.Println("Tipe Ongkir Tidak Tersedia")
		}
	}
	if ongkir == "reguler" {
		harga_ongkir = 4000
	} else if ongkir == "sameday" {
		harga_ongkir = 15000
	} else if ongkir == "instant" {
		harga_ongkir = 30000
	}
	fmt.Println()

	
	if harga_total >= 150000 {
		harga_voucher = harga_total * 35 / 100
	} else {
    harga_voucher = 0
    fmt.Println("Voucher Diskon 35% Tidak Dapat Digunakan")
	}

	if ongkir == "reguler" {
		harga_ongkir -= (harga_ongkir * 100 / 100)
	} else if ongkir == "instant" {
		harga_ongkir -= (harga_ongkir * 30 / 100)
	}

	harga_total_akhir += harga_total - harga_voucher + harga_ongkir
	fmt.Println("=======================")
	fmt.Println("DAFTAR PEMBELIAN PRODUK")
	fmt.Println("=======================")
	fmt.Println(daftar)
	fmt.Println("Harga Awal       : Rp",harga_total)
	fmt.Println("Harga Potongan   : Rp", harga_voucher)
	fmt.Println("Biaya Ongkir     : Rp", harga_ongkir)
	fmt.Println("Biaya Akhir      : Rp",harga_total_akhir)
	fmt.Println("=======================")
}