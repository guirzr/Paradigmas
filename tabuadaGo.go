package main
import "fmt"

func main() {

	numero := 6
	fmt.Printf("Tabuada do número %d\n", numero)

	for i := 1; i <= 10; i++{
		resultado := numero * i
		fmt.Printf("%d x %d  = %d\n", numero, i, resultado)
	}

}