package main

import (
	"fmt"
)

func main() {
	var lanjut bool = true
	var jumlah, i int
	var C, hasil float64
	var X, satuan, lagi string

	for lanjut {
		fmt.Println("Mau Konversi berapa suhu sekaligus? : ")
		fmt.Scan(&jumlah)

		if jumlah <= 0 {
			fmt.Println("Jumlah harus lebih dari 0.")
		} else {
			for i = 1; i <= jumlah; i++ {
				fmt.Println("Konversi Data Celcius")
				fmt.Println("Masukan konversi dari Celcius ke R/F/K: ")
				fmt.Scan(&X)

				fmt.Println("Masukan suhu celciusnya: ")
				fmt.Scan(&C)

				if X == "R" || X == "r" {
					hasil = C * (4.0 / 5.0)
					satuan = "R"
					fmt.Println("Hasil : ", hasil, "satuan: ", satuan)

				} else if X == "F" || X == "f" {
					hasil = C*(9.0/5.0) + 32
					satuan = "F"
					fmt.Println("Hasil: ", hasil, "satuan:", satuan)
				} else if X == "K" || X == "k" {
					hasil = C + 273.15
					satuan = "K"
					fmt.Println("Hasil: ", hasil, "satuan", satuan)
				} else {
					fmt.Println("Data yang dimasukan tidak sesuai")
				}
			}
		}

		fmt.Println("Ingin melakukan konversi lagi? (y/n): ")
		fmt.Scan(&lagi)
		if lagi == "y" || lagi == "Y" {
			lanjut = true
		} else if lagi == "n" || lagi == "N" {
			lanjut = false
		} else {
			fmt.Println("Maaf Huruf Yang Anda Masukan Salah.")
		}

	}

	fmt.Println("Program Selesai, Terima Kasih")
}
