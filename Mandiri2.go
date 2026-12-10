package main

import "fmt"

func main() {
	var bilangan float64
	var nilai int

	fmt.Print("Masukkan bilangan desimal: ")
	fmt.Scan(&bilangan)

	nilai = int(bilangan * 10)

	for nilai < ((int(bilangan) + 1) * 10) {
		nilai++
		fmt.Printf("%.1f\n", float64(nilai)/10)
	}
}
