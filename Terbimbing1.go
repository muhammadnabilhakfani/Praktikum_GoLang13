package main
import "fmt"

func main() {
	var kata string
	var jumlahPengulangan int
	var count int
	var selesai bool

	fmt.Scan(&kata)
	fmt.Scan(&jumlahPengulangan)

	for selesai = false; !selesai; {
		fmt.Println(kata)
		count++
		selesai = count >= jumlahPengulangan
}
}
