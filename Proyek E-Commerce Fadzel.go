package main

import (
	"fmt"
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
	var jumlah_kopi int = 50
	var jumlah_cokelat int = 50
	var jumlah_yoghurt int = 50
	var jumlah_topi int = 50
	var jumlah_kaos int = 50
	var jumlah_sepatu int = 50
	var jumlah_facewash int = 50
	var jumlah_moisturizer int = 50
	var jumlah_sunscreen int = 50

	fmt.Println("Fadzel E-Commerce")
	fmt.Println("========================")

	for category != "bayar" {
		fmt.Println("Kategori")
		fmt.Println("Makanan | Style | Skincare")
		fmt.Println("========================")

		fmt.Print("Pilih Kategori (ketik bayar jika sudah): ")
		fmt.Scan(&category)
		category = strings.ToLower(category)

		if category == "makanan" {
			fmt.Println("===========================")
			fmt.Println("Daftar Produk Kategori Makanan")
			fmt.Println("===========================")
			fmt.Println("1. Kopi       : Rp34.000")
			fmt.Println("2. Cokelat    : Rp25.000")
			fmt.Println("3. Yoghurt    : Rp27.000")

			product = ""
			for product != "selesai" {
				fmt.Print("Masukkan Nama Produk (ketik selesai untuk ganti kategori): ")
				fmt.Scan(&product)
				product = strings.ToLower(product)

				if product == "kopi" {
					if jumlah_kopi == 0 {
						fmt.Println("Maaf Stok Kopi Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_kopi)
							} else if jumlah_kopi < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_kopi)
							} else {
								jumlah_kopi = jumlah_kopi - jumlah
								valid = true
							}
						}
						harga = 34000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Kopi x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Kopi: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product == "cokelat" {
					if jumlah_cokelat == 0 {
						fmt.Println("Maaf Stok Cokelat Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_cokelat)
							} else if jumlah_cokelat < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_cokelat)
							} else {
								jumlah_cokelat = jumlah_cokelat - jumlah
								valid = true
							}
						}
						harga = 25000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Cokelat x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Cokelat: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product == "yoghurt" {
					if jumlah_yoghurt == 0 {
						fmt.Println("Maaf Stok Yoghurt Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_yoghurt)
							} else if jumlah_yoghurt < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_yoghurt)
							} else {
								jumlah_yoghurt = jumlah_yoghurt - jumlah
								valid = true
							}
						}
						harga = 27000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Yoghurt x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Yoghurt: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product != "selesai" {
					fmt.Println("Produk Tidak Tersedia")
				}
			}
		} else if category == "style" {
			fmt.Println("=====================================")
			fmt.Println("Daftar Produk Category Style Tersedia")
			fmt.Println("=====================================")
			fmt.Println("1. Topi       : Rp120.000")
			fmt.Println("2. Kaos       : Rp145.000")
			fmt.Println("3. Sepatu     : Rp630.000")

			product = ""
			for product != "selesai" {
				fmt.Print("Masukkan Nama Produk (ketik selesai untuk ganti kategori): ")
				fmt.Scan(&product)
				product = strings.ToLower(product)

				if product == "topi" {
					if jumlah_topi == 0 {
						fmt.Println("Maaf Stok Topi Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_topi)
							} else if jumlah_topi < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_topi)
							} else {
								jumlah_topi = jumlah_topi - jumlah
								valid = true
							}
						}
						harga = 120000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Topi x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Topi: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product == "kaos" {
					if jumlah_kaos == 0 {
						fmt.Println("Maaf Stok Kaos Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_kaos)
							} else if jumlah_kaos < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_kaos)
							} else {
								jumlah_kaos = jumlah_kaos - jumlah
								valid = true
							}
						}
						harga = 145000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Kaos x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Kaos: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product == "sepatu" {
					if jumlah_sepatu == 0 {
						fmt.Println("Maaf Stok Sepatu Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_sepatu)
							} else if jumlah_sepatu < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_sepatu)
							} else {
								jumlah_sepatu = jumlah_sepatu - jumlah
								valid = true
							}
						}
						harga = 630000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Sepatu x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Sepatu: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product != "selesai" {
					fmt.Println("Produk Tidak Tersedia")
				}
			}
		} else if category == "skincare" {
			fmt.Println("========================================")
			fmt.Println("Daftar Produk Category Skincare Tersedia")
			fmt.Println("========================================")
			fmt.Println("1. Facewash   : Rp73.000")
			fmt.Println("2. Moisturizer: Rp63.000")
			fmt.Println("3. Sunscreen  : Rp54.000")

			product = ""
			for product != "selesai" {
				fmt.Print("Masukkan Nama Produk (ketik selesai untuk ganti kategori): ")
				fmt.Scan(&product)
				product = strings.ToLower(product)

				if product == "facewash" {
					if jumlah_facewash == 0 {
						fmt.Println("Maaf Stok Facewash Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_facewash)
							} else if jumlah_facewash < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_facewash)
							} else {
								jumlah_facewash = jumlah_facewash - jumlah
								valid = true
							}
						}
						harga = 73000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Facewash x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Facewash: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product == "moisturizer" {
					if jumlah_moisturizer == 0 {
						fmt.Println("Maaf Stok Moisturizer Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_moisturizer)
							} else if jumlah_moisturizer < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_moisturizer)
							} else {
								jumlah_moisturizer = jumlah_moisturizer - jumlah
								valid = true
							}
						}
						harga = 63000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Moisturizer x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Moisturizer: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product == "sunscreen" {
					if jumlah_sunscreen == 0 {
						fmt.Println("Maaf Stok Sunscreen Habis")
					} else {
						valid := false
						for !valid {
							var teks string
							fmt.Print("Jumlah (Isi Hanya Angka): ")
							fmt.Scan(&teks)

							angka := true
							jumlah = 0
							for i := 0; i < len(teks) && angka; i++ {
								if teks[i] < '0' || teks[i] > '9' {
									angka = false
								} else if jumlah <= 50 {
									jumlah = jumlah*10 + int(teks[i]-'0')
								}
							}

							if !angka {
								fmt.Println("Masukkan Hanya Angka lebih dari 0")
							} else if jumlah < 1 || jumlah > 50 {
								fmt.Println("Jumlah melebihi stok/input tidak valid")
								fmt.Println("Stok toko :", jumlah_sunscreen)
							} else if jumlah_sunscreen < jumlah {
								fmt.Println("Maaf Stok hanya Tersisa", jumlah_sunscreen)
							} else {
								jumlah_sunscreen = jumlah_sunscreen - jumlah
								valid = true
							}
						}
						harga = 54000
						harga_total += harga * jumlah
						daftar += fmt.Sprintf("Sunscreen x%d : Rp%d\n", jumlah, harga*jumlah)
						fmt.Println("Harga Sunscreen: Rp", harga, "x", jumlah)
						fmt.Println("Total Pesanan: Rp", harga_total)
					}

				} else if product != "selesai" {
					fmt.Println("Produk Tidak Tersedia")
				}
			}
		} else if category != "bayar" {
			isAngka := true
			for i := 0; i < len(category) && isAngka; i++ {
				if category[i] < '0' || category[i] > '9' {
					isAngka = false
				}
			}
			if isAngka {
				fmt.Println("masukan hanya huruf")
			} else {
				fmt.Println("Kategori Tidak Tersedia")
			}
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
	fmt.Println("Tersedia Voucher")
	fmt.Println("1. Voucher Diskon 35% (Pembelian minimal Rp150.000)")
	fmt.Println("2. Voucher Gratis Ongkir Reguler")
	fmt.Println("3. Voucher Ongkir Instant 30%")

	fmt.Println("Ongkir Tersedia")
	fmt.Println("1. Reguler 2-3 hari        : Rp4.000")
	fmt.Println("2. sameday sampai hari ini : Rp15.000")
	fmt.Println("3. Instant 1-3 Jam         : Rp30.000")
	fmt.Println("Pilih Ongkir yang Tersedia (masukkan nama jenis ongkir): ")

	if harga_total == 0 {
		harga_ongkir = 0
	} else {
		for ongkir != "reguler" && ongkir != "sameday" && ongkir != "instant" {
			fmt.Scan(&ongkir)
			ongkir = strings.ToLower(ongkir)
			if ongkir == "reguler" || ongkir == "sameday" || ongkir == "instant" {
				if ongkir == "reguler" {
					harga_ongkir = 4000
				} else if ongkir == "sameday" {
					harga_ongkir = 15000
				} else if ongkir == "instant" {
					harga_ongkir = 30000
				}
			} else {
				fmt.Println("Tipe Ongkir Tidak Tersedia")
			}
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
	fmt.Println("Harga Awal       : Rp", harga_total)
	fmt.Println("Harga Potongan   : Rp", harga_voucher)
	fmt.Println("Biaya Ongkir     : Rp", harga_ongkir)
	fmt.Println("Biaya Akhir      : Rp", harga_total_akhir)
	fmt.Println("=======================")
}
