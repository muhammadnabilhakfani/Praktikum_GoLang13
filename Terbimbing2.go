package main
import "fmt"

func main() {
	var bilangan int
	var ispositive bool

	for ispositive = false; !ispositive; {
		fmt.Scan(&bilangan)
		ispositive = bilangan > 0
	}
	fmt.Print("Bilangan", bilangan , "merupakan bilangan bulat positif")
}
