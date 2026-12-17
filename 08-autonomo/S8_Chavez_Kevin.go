package main

import (
	"errors"
	"fmt"
)

var (
	ErrNoDisponible = errors.New("libro no disponible")
	ErrNoEncontrado = errors.New("libro no encontrado")
)

type Libro struct {
	Titulo     string
	Anio       int
	Disponible bool
}

type Biblioteca struct {
	Nombre string
	Libros []Libro
}

func (l *Libro) Prestar() error {
	if !l.Disponible {
		return ErrNoDisponible
	}
	l.Disponible = false
	return nil
}

func (l *Libro) Devolver() {
	l.Disponible = true
}

func (l Libro) String() string {
	estado := "prestado"
	if l.Disponible {
		estado = "disponible"
	}
	return fmt.Sprintf("%s (%d) - %s", l.Titulo, l.Anio, estado)
}

func (b *Biblioteca) Agregar(l Libro) {
	b.Libros = append(b.Libros, l)
}

func (b *Biblioteca) Buscar(titulo string) (*Libro, error) {
	for i := range b.Libros {
		if b.Libros[i].Titulo == titulo {
			return &b.Libros[i], nil
		}
	}
	return nil, ErrNoEncontrado
}

func (b Biblioteca) Disponibles() []Libro {
	var res []Libro
	for _, l := range b.Libros {
		if l.Disponible {
			res = append(res, l)
		}
	}
	return res
}

func main() {
	b := Biblioteca{Nombre: "Biblioteca UIDE"}
	b.Agregar(Libro{Titulo: "Atlas del mar", Anio: 2015, Disponible: true})
	b.Agregar(Libro{Titulo: "Cuentos de la luna", Anio: 2019, Disponible: true})
	b.Agregar(Libro{Titulo: "Poemas del rio", Anio: 2021, Disponible: true})

	for _, l := range b.Libros {
		fmt.Println(l)
	}

	atlas, err := b.Buscar("Atlas del mar")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(atlas.Prestar())
	fmt.Println(atlas.Prestar())
	fmt.Println("disponibles:", len(b.Disponibles()))

	if _, err := b.Buscar("Mapas"); errors.Is(err, ErrNoEncontrado) {
		fmt.Println("error:", err)
	}

	atlas.Devolver()
	fmt.Println(b.Libros[0])
	fmt.Println("disponibles:", len(b.Disponibles()))
}
