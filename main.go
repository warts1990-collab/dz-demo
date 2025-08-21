package main

import "fmt"

func main() {
	USDRUB := 80.42
	USDEUR := 0.86
	EUR := USDRUB / USDEUR
	fmt.Print(EUR)
}
