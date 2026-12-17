# 08-autonomo · Préstamos de la "Biblioteca UIDE"

Programa en Go hecho a partir del diagrama de clases: `Libro` (Prestar, Devolver, String) y `Biblioteca` (Agregar, Buscar, Disponibles), con los errores `ErrNoDisponible` y `ErrNoEncontrado`. Agrega 3 libros, presta "Atlas del mar" dos veces, cuenta los disponibles, busca un libro que no existe y lo devuelve.

**Ejecutar:** `go run .`

**Salida obtenida:** los 3 libros "disponible" · `<nil>` · `libro no disponible` · `disponibles: 2` · `error: libro no encontrado` · `Atlas del mar (2015) - disponible` · `disponibles: 3`.

**Receptores:** por puntero `Prestar`, `Devolver`, `Agregar` y `Buscar`, porque cambian el libro o la biblioteca, o necesitan devolver la dirección del libro real dentro del slice. Por valor `String` y `Disponibles`, porque solo leen datos y no modifican nada.
