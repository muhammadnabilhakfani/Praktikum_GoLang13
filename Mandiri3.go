package main

import "fmt"

func main() {
	var target, donasi, total int
	var jumlahDonatur int

	fmt.Print("Masukkan target donasi: ")
	fmt.Scan(&target)

	total = 0
	jumlahDonatur = 0

	for total < target {
		fmt.Print("Masukkan jumlah donasi: ")
		fmt.Scan(&donasi)

		jumlahDonatur++
		total += donasi

		fmt.Printf("Donatur %d: Menyumbang %d. Total terkumpul: %d\n",
			jumlahDonatur, donasi, total)
	}

	fmt.Printf("Target tercapai! Total donasi: %d dari %d donatur.\n",
		total, jumlahDonatur)
}
