package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("=== Parte 1: Slice de títulos ===")
	var titulos []string
	titulos = append(titulos, "Cuentos de la luna", "Atlas del mar", "Poemas del río", "Mapas antiguos")
	sort.Strings(titulos)
	fmt.Println("Títulos:", titulos)
	fmt.Println("len:", len(titulos), "cap:", cap(titulos))

	titulos = append(titulos, "Jardines de papel")
	fmt.Println("Títulos:", titulos)
	fmt.Println("len:", len(titulos), "cap:", cap(titulos))

	fmt.Println()
	fmt.Println("=== Parte 2: Map de stock ===")
	stock := map[string]int{
		"Cuentos de la luna": 12,
		"Atlas del mar":      5,
		"Poemas del río":     0,
		"Mapas antiguos":     8,
	}

	if cantidad, ok := stock["Atlas del mar"]; ok {
		fmt.Println("Atlas del mar tiene", cantidad, "ejemplares")
	}

	if _, ok := stock["Libro fantasma"]; !ok {
		fmt.Println("Libro fantasma no existe")
	}

	stock["Atlas del mar"] += 10
	delete(stock, "Poemas del río")
	fmt.Println("len(stock):", len(stock))
	fmt.Println("Stock:", stock)

	fmt.Println()
	fmt.Println("=== Parte 3: Alias y copia ===")
	primeros := titulos[:2]
	primeros[0] = "MODIFICADO"
	fmt.Println("titulos[0]:", titulos[0])
	fmt.Println("primeros[0]:", primeros[0])

	independiente := make([]string, 2)
	copy(independiente, titulos[:2])
	independiente[1] = "OTRO"
	fmt.Println("titulos[1]:", titulos[1])
	fmt.Println("independiente[1]:", independiente[1])
}
