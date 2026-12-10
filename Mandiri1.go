package main

import "fmt"

func main() {
	var bilangan int
	var jumlah int

	fmt.Print("Masukkan bilangan: ")
	fmt.Scan(&bilangan)

	jumlah = 0

	for bilangan > 0 {
		bilangan = bilangan / 10
		jumlah++
	}

	fmt.Println("Jumlah digit:", jumlah)
}
