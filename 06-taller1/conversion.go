package main

import (
	"fmt"
)

func main() {
	marca := "Toyota"
	litros := 40
	km := 85400.5
	consumo := km / float64(litros)

	fmt.Printf("consumo: %.2f km/L (%s)\n", consumo, marca)
}
