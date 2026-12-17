package main

import (
	"fmt"
	"sort"
)

func claves(m map[string][]float64) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func recargar(montos []float64, extra float64) {
	for i := range montos {
		montos[i] += extra
	}
}

func main() {
	categorias := []string{"Bebidas", "Snacks", "Bebidas", "Aseo", "Snacks", "Bebidas", "Aseo", "Snacks", "Bebidas"}
	montos := []float64{2.50, 1.20, 3.00, 4.75, 0.90, 2.00, 6.25, 1.50, 1.75}

	ventas := make(map[string][]float64)
	for i, c := range categorias {
		ventas[c] = append(ventas[c], montos[i])
	}

	for _, c := range claves(ventas) {
		fmt.Printf("%s: %d ventas\n", c, len(ventas[c]))
	}

	totales := make(map[string]float64)
	for c, ms := range ventas {
		for _, m := range ms {
			totales[c] += m
		}
	}

	mayor := ""
	for _, c := range claves(ventas) {
		fmt.Printf("total %s: %.2f\n", c, totales[c])
		if mayor == "" || totales[c] > totales[mayor] {
			mayor = c
		}
	}
	fmt.Printf("mayor: %s %.2f\n", mayor, totales[mayor])

	recargar(ventas["Aseo"], 0.25)
	fmt.Println("Aseo con recargo:", ventas["Aseo"])

	if _, ok := ventas["Lacteos"]; !ok {
		fmt.Println("Lacteos no existe")
	}

	for c, t := range totales {
		if t < 5 {
			delete(ventas, c)
			delete(totales, c)
		}
	}
	fmt.Println("categorias:", len(ventas), claves(ventas))
}
