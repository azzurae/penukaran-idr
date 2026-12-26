package main

import "fmt"

func main() {
	var rateKRW float64 = 0.07241707
	var rateUSD float64 = 0.000054277
	var pilihan int = -1
	var jumlahKali int = 0
	var idr float64 = 0
	var hasil float64 = 0
	var totalTransaksi int = 0
	var i int = 0

	for pilihan != 0 {
		fmt.Println("=== Penukaran IDR ===")
		fmt.Println("1. IDR ke KRW")
		fmt.Println("2. IDR ke USD")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih transaksi: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			fmt.Print("Mau tukar ke KRW berapa kali? ")
			fmt.Scan(&jumlahKali)

			if jumlahKali <= 0 {
				fmt.Println("Jumlah kali harus lebih dari 0.")
			} else {
				for i = 1; i <= jumlahKali; i = i + 1 {
					fmt.Println("Transaksi KRW ke-", i)
					fmt.Print("Masukkan IDR: ")
					fmt.Scan(&idr)

					if idr <= 0 {
						fmt.Println("Harus lebih dari 0.")
					} else {
						hasil = idr * rateKRW
						totalTransaksi = totalTransaksi + 1
						fmt.Println("Hasil KRW:", hasil)
					}
				}
			}
		} else if pilihan == 2 {
			fmt.Print("Mau tukar ke USD berapa kali? ")
			fmt.Scan(&jumlahKali)

			if jumlahKali <= 0 {
				fmt.Println("Jumlah kali harus lebih dari 0.")
			} else {
				for i = 1; i <= jumlahKali; i = i + 1 {
					fmt.Println("Transaksi USD ke-", i)
					fmt.Print("Masukkan IDR: ")
					fmt.Scan(&idr)

					if idr <= 0 {
						fmt.Println("Harus lebih dari 0.")
					} else {
						hasil = idr * rateUSD
						totalTransaksi = totalTransaksi + 1
						fmt.Println("Hasil USD:", hasil)
					}
				}
			}
		} else if pilihan == 0 {
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}

	fmt.Println("Ringkasan sesi:")
	fmt.Println("Total transaksi berhasil:", totalTransaksi)
}
