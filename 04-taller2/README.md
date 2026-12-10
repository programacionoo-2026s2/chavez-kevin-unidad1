# 04-taller2 · Calculadora de línea de comandos

**Estudiante:** Kevin Steven Chávez Reyes  
**Materia:** IFT 365 Programación Orientada a Objetos · Unidad 1 · Clase 4 (control de flujo)

## Descripción

Es una calculadora que se usa desde la terminal. Recibe dos números y un operador, elige la operación con un `switch` y muestra el resultado. Si algo está mal (faltan datos, un operando no es número, el operador no existe o se divide entre cero), escribe un mensaje claro en **stderr** y termina con un código de salida distinto de 0, así quien la usa sabe qué falló y cómo corregirlo.

Operadores válidos: `+`, `-`, `x`, `*` y `/`.

## Cómo ejecutar

```powershell
cd 04-taller2
go build -o calc.exe .
.\calc.exe 12.5 x 4
echo $LASTEXITCODE
```

En Linux, macOS o Git Bash: `go build -o calc .`, luego `./calc 12.5 x 4` y `echo $?`.

| Código de salida | Significado |
|---|---|
| 0 | La operación salió bien y se imprimió `<a> <operador> <b> = <resultado>` |
| 1 | Algún operando no es número, el operador no es válido o hay división entre cero |
| 2 | Uso incorrecto: no hay exactamente 3 argumentos |

## Pruebas realizadas

Probé con `calc.exe` compilado en PowerShell (Windows 11):

| # | Comando | Salida obtenida | Código |
|---|---|---|---|
| 1 | `calc 12.5 x 4` | `12.5 x 4 = 50` | 0 |
| 2 | `calc 7 - 10` | `7 - 10 = -3` | 0 |
| 3 | `calc 9 / 2` | `9 / 2 = 4.5` | 0 |
| 4 | `calc 2 "*" 3` | `2 * 3 = 6` | 0 |
| 5 | `calc 9 / 0` | `error: división por cero` (stderr) | 1 |
| 6 | `calc 3 % 2` | `operador no soportado: "%"` (stderr) | 1 |
| 7 | `calc a + 1` | `los operandos deben ser números` (stderr) | 1 |
| 8 | `calc 5 +` | `uso: calc <a> <+\|-\|x\|*\|/> <b>` (stderr) | 2 |
| extra | `calc 2 * 3` (sin comillas) | `2 * 3 = 6` | 0 |

## Preguntas

**a) ¿Por qué conviene aceptar `x` además de `*`?**

En bash, zsh y Git Bash, un `*` sin comillas no le llega al programa como texto: la terminal lo reemplaza antes por los nombres de los archivos de la carpeta. En mi carpeta eso convertiría `calc 2 * 3` en algo como `calc 2 calc go.mod main.go 3`, que ya no son 3 argumentos, así que mi programa caería en la validación de la línea 10 (`if len(os.Args) != 4`) y mostraría la línea de uso con código 2. Por eso en la línea 28 puse `case "x", "*":`: con `x` la multiplicación funciona en cualquier terminal sin tener que acordarse de las comillas.

En mi caso usé **PowerShell**, y ahí el `*` sin comillas sí funcionó (`2 * 3 = 6`, código 0), porque PowerShell no expande el asterisco cuando llama a un programa externo como `calc.exe`. Igual dejé el `x`, porque si alguien usa la calculadora desde Git Bash o Linux sí le fallaría.

**b) ¿Por qué se comprueba `b == 0` antes de dividir?**

Porque dividir entre cero no tiene un resultado válido. En mi código la comprobación está en las líneas 31 a 34, dentro de `case "/"`, antes de hacer `r = a / b`. Si la quitara, el programa no se caería: como `a` y `b` son `float64`, Go no da panic y devuelve infinito, así que imprimiría `9 / 0 = +Inf` y terminaría con código 0, como si todo hubiera salido bien. Eso es justo lo que el contexto del taller quiere evitar: una calculadora que da un resultado raro sin avisar. Con la comprobación, el usuario ve `error: división por cero` y el código 1.
