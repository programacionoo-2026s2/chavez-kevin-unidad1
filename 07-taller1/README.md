# 07-taller1 · Libros con structs, copia y puntero

**Estudiante:** Kevin Steven Chávez Reyes  
**Materia:** IFT 365 Programación Orientada a Objetos · Unidad 1 · Clase 7

## Descripción

El programa modela los libros de una librería pequeña. Usa dos structs:

- `Autor`, con `Nombre` y `Pais`.
- `Libro`, con `Titulo`, `Paginas`, `Precio` y un campo `Autor` de tipo `Autor` (struct anidado: un libro "tiene un" autor).

Crea dos libros de formas distintas (`l1` con nombres de campo y `l2` de forma posicional), cambia el precio de uno, aplica un descuento con dos funciones (una que recibe una **copia** y otra que recibe un **puntero**) para comparar qué pasa con el libro original, y al final asigna el autor de `l1` e imprime los dos libros con su autor.

## Cómo ejecutar

```powershell
cd 07-taller1
go run .
```

| Línea | Qué imprime |
|---|---|
| 1 | `l1` con `%+v`: creado con nombres de campo y sin autor, por eso el autor sale vacío (valor cero) |
| 2 | `l2` con `%+v`: creado de forma posicional, con todos sus campos y su autor |
| 3 | El título de `l1` y su precio después de `l1.Precio = 10` |
| 4 | El precio de `l2` después de `aplicarDescuentoCopia(l2, 20)`: no cambia |
| 5 | El precio de `l2` después de `aplicarDescuento(&l2, 20)`: baja 20 % |
| 6 y 7 | Cada libro con su autor y país, usando `l.Autor.Nombre` y `l.Autor.Pais` |

## Pruebas realizadas

Mi salida real con `go run .` (Windows, PowerShell):

```
{Titulo:Cuentos de la luna Paginas:180 Precio:12.5 Autor:{Nombre: Pais:}}
{Titulo:Atlas del mar Paginas:320 Precio:25 Autor:{Nombre:Rosa Vega Pais:Peru}}
Cuentos de la luna 10
copia: 25
puntero: 20
Cuentos de la luna de Ana Mora (Chile)
Atlas del mar de Rosa Vega (Peru)
```

Coincide línea por línea con la salida esperada del taller. También pasé `gofmt -l .` (no listó archivos) y `go vet ./...` (sin avisos).

Para el paso 10 quité el `&` de la llamada en la línea 38 y ejecuté `go build .`:

```
# taller1
.\main.go:38:19: cannot use l2 (variable of struct type Libro) as *Libro value in argument to aplicarDescuento
```

Después devolví el archivo a su versión correcta con `git checkout -- main.go` y volví a ejecutarlo para confirmar las 7 líneas.

## Preguntas

**a) ¿Por qué después de `aplicarDescuentoCopia(l2, 20)` el precio sigue en 25 y después de `aplicarDescuento(&l2, 20)` baja a 20?**

Porque en Go los structs se pasan **por valor**. La función de la línea 17, `func aplicarDescuentoCopia(l Libro, pct float64)`, recibe un `Libro`, así que Go le entrega una copia completa de `l2`. La línea 18 sí le resta el 20 % al precio, pero se lo resta a la copia, que desaparece cuando termina la función. El `l2` del `main` nunca se entera, por eso imprime `copia: 25`.

En cambio, la función de la línea 21, `func aplicarDescuento(l *Libro, pct float64)`, recibe un `*Libro`, o sea un puntero: la dirección de memoria del libro original. En la línea 38 la llamo con `&l2`, que es justamente la dirección de `l2`. Entonces, cuando la línea 22 hace `l.Precio -= ...`, está cambiando el precio del `l2` real (Go desreferencia solo, es como escribir `(*l).Precio`). Por eso después imprime `puntero: 20`: 25 menos el 20 % de 25 (que es 5) da 20.

**b) ¿Qué mensaje te da Go si llamas `aplicarDescuento(l2, 20)` sin el `&`, y qué te dice ese mensaje sobre lo que espera la función?**

El programa ni siquiera compila. Go me dio:

```
.\main.go:38:19: cannot use l2 (variable of struct type Libro) as *Libro value in argument to aplicarDescuento
```

El mensaje dice que en la línea 38, columna 19, le estoy pasando `l2`, que es un valor de tipo `Libro`, pero la función `aplicarDescuento` espera un `*Libro` (un puntero a Libro). Para Go son dos tipos distintos y no convierte uno en el otro por su cuenta. La función necesita la dirección del libro para poder modificar el original, y esa dirección se obtiene con `&l2`. Lo bueno es que el error sale al compilar, así que no hay forma de que el programa corra creyendo que aplicó el descuento cuando en realidad no lo hizo.
