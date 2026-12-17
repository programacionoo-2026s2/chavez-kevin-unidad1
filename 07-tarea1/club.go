package main

import "fmt"

type Direccion struct {
	Ciudad string
	Calle  string
}

type Estudiante struct {
	Nombre    string
	Edad      int
	Direccion Direccion
	Notas     []float64
}

type Club struct {
	Nombre      string
	Estudiantes []Estudiante
}

func agregar(c *Club, e Estudiante) {
	c.Estudiantes = append(c.Estudiantes, e)
}

func cumplirAniosCopia(e Estudiante) {
	e.Edad++
}

func cumplirAnios(e *Estudiante) {
	e.Edad++
}

func imprimirEdades(c Club) {
	for _, e := range c.Estudiantes {
		fmt.Printf("  %s: %d\n", e.Nombre, e.Edad)
	}
}

func main() {
	fmt.Println("=== Parte 2: Del diagrama al código ===")
	club := Club{Nombre: "Gophers UIDE"}
	agregar(&club, Estudiante{"Ana", 20, Direccion{"Quito", "Av. Sol"}, []float64{8, 9}})
	agregar(&club, Estudiante{"Luis", 22, Direccion{"Guayaquil", "Calle 10"}, []float64{6, 7}})
	agregar(&club, Estudiante{"Eva", 19, Direccion{"Cuenca", "Av. Luna"}, []float64{9.5}})
	fmt.Println("Club:", club.Nombre)
	fmt.Println("Cantidad de estudiantes:", len(club.Estudiantes))

	fmt.Println()
	fmt.Println("=== Parte 3: Copia frente a puntero ===")
	cumplirAniosCopia(club.Estudiantes[0])
	fmt.Println("Después de cumplirAniosCopia:", club.Estudiantes[0].Nombre, club.Estudiantes[0].Edad)
	cumplirAnios(&club.Estudiantes[0])
	fmt.Println("Después de cumplirAnios:", club.Estudiantes[0].Nombre, club.Estudiantes[0].Edad)

	fmt.Println()
	fmt.Println("=== Parte 4: Colecciones de structs ===")
	for _, e := range club.Estudiantes {
		e.Edad += 10
	}
	fmt.Println("Edades después del range con copia:")
	imprimirEdades(club)

	for i := range club.Estudiantes {
		club.Estudiantes[i].Edad += 10
	}
	fmt.Println("Edades después del range con índice:")
	imprimirEdades(club)

	porNombre := map[string]Estudiante{}
	for _, e := range club.Estudiantes {
		porNombre[e.Nombre] = e
	}

	if eva, ok := porNombre["Eva"]; ok {
		fmt.Println("Ciudad de Eva:", eva.Direccion.Ciudad)
		eva.Edad++
		porNombre["Eva"] = eva
	}
	fmt.Println("Edad de Eva en el map:", porNombre["Eva"].Edad)
}
