# 06-tarea1 · Ventas por categoría con un map de slices

Agrupa las ventas de una tienda en `map[string][]float64`, calcula el total por categoría, aplica un recargo y elimina las categorías con total menor a 5. Ejecutar: `go run .`

1. **Agrupar con append:** si la categoría `c` no existe, `ventas[c]` devuelve el valor cero de un slice, que es `nil`. `append` sí funciona sobre un slice `nil`: crea uno nuevo con el monto, y al guardarlo en `ventas[c]` la categoría queda creada.
2. **Orden del map:** Go recorre los maps en un orden aleatorio que cambia en cada ejecución. Por eso `claves` ordena con `sort.Strings`; si recorriera el map directo, las líneas podrían salir en otro orden cada vez y no coincidirían con la salida pedida.
3. **Alias:** un slice guarda un puntero al arreglo de datos. `recargar` recibe una copia del slice, pero esa copia apunta al mismo arreglo que `ventas["Aseo"]`, así que al cambiar `montos[i]` cambia el dato del map, aunque la función no devuelva nada: quedó en `[5 6.5]`.
4. **Comma-ok y delete:** sin comma-ok, `ventas["Lacteos"]` devolvería `nil` (con `len` 0) y no sabría si la categoría existe vacía o no existe. Con `ok` en `false` sé que no existe. `delete` con una clave que no existe no hace nada y no da error.
