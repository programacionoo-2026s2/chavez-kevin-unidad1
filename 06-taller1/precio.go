package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "uso: precio <valor> <categoria>")
		os.Exit(2)
	}
	valor, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil || valor <= 0 {
		fmt.Fprintln(os.Stderr, "valor invalido")
		os.Exit(1)
	}

	total := valor
	switch cat := os.Args[2]; cat {
	case "A":
		total = valor * 0.80
	case "B", "C":
		total = valor * 0.90
	default:
		fmt.Fprintf(os.Stderr, "categoria %q desconocida\n", cat)
	}
	fmt.Printf("%.2f\n", total)
}
