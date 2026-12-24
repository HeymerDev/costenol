# Especificación de Costeñol

Este documento describe cómo se comporta Costeñol en su implementación en Go (`main.go` e `internal/`).

El lenguaje nació como un CLI en JavaScript, con una IDE web (versión 1.0.2, guardada en el tag [`js-v1.0.2`](https://github.com/HeymerDev/costenol/tree/js-v1.0.2)). La versión en Go se comporta igual, salvo las rarezas marcadas como **corregida** en la [sección 7](#7-rarezas) y las diferencias de la [sección 9](#9-diferencias-con-el-cli-en-javascript).

Cada comportamiento está respaldado por un caso en [`testdata/cases/`](../testdata/cases). Los casos se citan por su número: `12` es `12-error-incompatible-types.pqek`.

---

## 1. Uso del CLI

```
costenol <archivo.pqek>
costenol --check <archivo.pqek>
costenol --help       (o -h)
costenol --version    (o -v)
```

| Situación | Salida estándar | Salida de error | Código de salida |
|---|---|---|---|
| Programa correcto | Lo que imprima el programa | | 0 |
| Hay errores de compilación | Un error por línea, en orden | | 1 |
| Error durante la ejecución (división por cero o se acabaron los datos para capturar) | Lo impreso hasta ese momento y el error | | 1 |
| `--check <archivo>`: revisa sin ejecutar. Con `-` lee el programa de la entrada estándar | Nada si no hay errores; si los hay, uno por línea | | 0 o 1 |
| Sin argumento | `Debes enviar un archivo .pqek` | | 1 |
| El archivo no se puede leer | | `No se pudo leer el archivo '<ruta>': <motivo>` | 1 |
| Falla la escritura de la salida | Lo que alcanzó a imprimirse | `Error al escribir la salida: <motivo>` | 1 |
| `--help` / `-h` | La ayuda | | 0 |
| `--version` / `-v` | `costenol <versión>` (`dev` si no es un release) | | 0 |

- El programa **se compila completo antes de ejecutarse**. Si hay al menos un error, no se ejecuta ninguna instrucción.
- La compilación **no se detiene en el primer error**: se reportan todos, en orden de línea.
- No se exige la extensión `.pqek`.

## 2. Estructura de un programa

- Un programa es una secuencia de **líneas**; cada línea no vacía es **una instrucción**, o el comienzo o el final de un bloque (sección 4.5).
- Antes de analizar una línea se le quitan los espacios del principio y del final, incluido el `\r` de los finales de línea de Windows y el BOM que algunos editores ponen al inicio del archivo.
- Las líneas vacías se ignoran. Las líneas se numeran desde 1, contando las vacías.
- Una instrucción no puede ocupar varias líneas, ni puede haber dos instrucciones en la misma línea.
- **No hay comentarios.**
- Toda instrucción termina en `;`. Las líneas que abren o cierran un bloque terminan en `{` o `}`, sin `;`.

## 3. Elementos léxicos

Dentro de una línea, los espacios entre elementos no importan: `x  Entero ;` es igual a `x Entero;`.

### Identificadores (nombres de variable)

- Patrón: `[a-zA-ZñÑ][a-zA-Z0-9ñÑ]*`: letras sin tilde, `ñ` y dígitos, sin empezar por un dígito. Por ejemplo `año`, `ñame`, `num1` (rareza R2). Distinguen mayúsculas de minúsculas.
- No admiten `_` ni letras con tilde: `canción` es error sintáctico.

### Palabras reservadas

`verdadero`, `falso`, `Mensaje`, `Captura`, `Entero`, `Real`, `Texto`, `Logico`, `Si`, `Sino`, `Y`, `O` y `No` no se pueden usar como nombre de variable. Como se distinguen las mayúsculas, `si`, `y` o `no` sí son nombres válidos. Hacerlo es `Error en línea N, columna C: 'verdadero' es una palabra reservada` (rareza R11).

### Tipos

`Entero`, `Real`, `Texto`, `Logico` (sin tilde y con mayúscula inicial).

### Literales

| Literal | Forma | Tipo |
|---|---|---|
| Entero | Dígitos: `42` | Entero |
| Real | Dígitos, punto y dígitos: `10.5`. `1.` es un entero seguido de un punto | Real |
| Texto | `"..."`, sin secuencias de escape; puede contener comas | Texto |
| Lógico | `verdadero` o `falso` | Logico |

No hay literales negativos: `-5` es una operación (sección 4.4).

### Signos

`.` `,` `=` `;` `(` `)` `+` `-` `*` `/` `==` `!=` `<` `<=` `>` `>=` `{` `}`. Cualquier otro carácter (por ejemplo `%`, `!` solo, `_` o una letra con tilde fuera de un texto) es error sintáctico.

## 4. Instrucciones

La forma de la línea decide qué instrucción es. Si no encaja en ninguna, el error es `Error sintáctico en línea N, columna C`.

### 4.1 Declaración

```
<nombre> <Tipo>;
```

- La variable queda **sin valor** hasta que se le asigne o capture algo. Usarla antes es un error de compilación: `La variable 'x' no tiene valor` (rareza R4).
- Declarar dos veces el mismo nombre es un error, aunque el tipo sea distinto.
- La variable existe desde su línea en adelante: usarla antes es "no definida".
- Una línea con error sintáctico no declara nada.

Casos: `01`, `02`, `11`, `39`.

### 4.2 Captura

```
<nombre> = Captura.<Tipo>();
```

- La variable debe estar declarada, y el tipo de la captura debe coincidir con el suyo.
- `Captura` no puede aparecer de ninguna otra forma: `x = Captura.Entero(5);`, `x = Captura;` o `x = 1 + Captura.Entero();` son error sintáctico.

**En ejecución:**

- Imprime el indicador `> ` sin salto de línea y lee una línea de la entrada estándar.
- Convierte lo leído según el tipo:

| Tipo | Acepta | Ejemplos válidos | Ejemplos inválidos |
|---|---|---|---|
| Entero | Un signo opcional y dígitos, con espacios alrededor | `17`, ` -8 `, `+3` | `12abc`, `12.5`, `abc`, línea vacía |
| Real | Un signo opcional y un número con o sin decimales | `3.75`, `5`, `.5`, `-0.5` | `2.5xyz`, `2,5`, `1e3` |
| Texto | La línea tal cual, sin el salto de línea | Cualquier línea, incluso vacía | |
| Logico | `verdadero` solo si la línea es exactamente `verdadero`; cualquier otra cosa es `falso` | Cualquier línea | |

- Si lo escrito no es válido para un Entero o un Real, imprime `Debes escribir un Entero` (o `un Real`) y vuelve a pedir el dato, hasta recibir uno válido (rareza R7).
- Si la entrada se acaba antes de recibir un dato, el programa termina con `Error en línea N, columna C: No hay más datos para capturar`.

- En una terminal, el Enter del usuario produce el salto de línea. Cuando la entrada viene de un archivo o una tubería no hay eco, así que el indicador queda pegado a la salida siguiente (rareza R13).

Casos: `05`–`08`, `13`, `19`, `36`, `37`.

### 4.3 Mensaje

```
Mensaje.Texto(<arg>, <arg>, ...);
```

- Tiene al menos un argumento. Cada argumento es un texto entre comillas o el nombre de una variable declarada; no se aceptan números ni operaciones.
- Es error sintáctico: sin argumentos, una coma al final o dos comas seguidas.
- Si hay varias variables no declaradas, solo se reporta la primera.

**En ejecución:**

- Concatena los argumentos **sin separador** e imprime una línea.
- Los textos se imprimen sin comillas y los lógicos como `verdadero` o `falso`.
- Un Entero se imprime sin decimales: `18`, `-3`.
- Un Real siempre muestra decimales, para distinguirlo de un Entero: `10.0`, `2.5`, `0.30000000000000004` (rareza R5). Los valores muy grandes o muy chicos usan exponente: `1e+21`, `1.5e-7`.

Casos: `01`, `02`, `18`, `32`, `33`, `43`.

### 4.4 Asignación

```
<nombre> = <expresión>;
```

El valor puede ser un literal, una variable o una operación. Gramática de las expresiones, de menor a mayor precedencia:

```
expresión   = conjunción { "O" conjunción }
conjunción  = negación { "Y" negación }
negación    = "No" negación | comparación
comparación = suma [ ("==" | "!=" | "<" | "<=" | ">" | ">=") suma ]
suma        = término { ("+" | "-") término }
término     = factor { ("*" | "/") factor }
factor      = "-" factor | primario
primario    = entero | real | texto | verdadero | falso | nombre | "(" expresión ")"
```

- `a - b - c` es `(a - b) - c`.
- `a O b Y c` es `a O (b Y c)`, y `No a == b` es `No (a == b)`.
- No se pueden encadenar comparaciones: `1 < x < 5` es error sintáctico. Se escribe `1 < x Y x < 5`.

**Tipos:**

| Operadores | Valores que aceptan | Resultado |
|---|---|---|
| `+` `-` `*` `/` | Entero y Real | Real si alguno es Real; si no, Entero |
| `<` `<=` `>` `>=` | Entero y Real, también mezclados | Logico |
| `==` `!=` | Dos números, dos Texto o dos Logico | Logico |
| `Y` `O` `No` | Logico | Logico |

**Validación:**

- La variable destino debe estar declarada; si no, no se revisa nada más de la línea.
- Las variables de la expresión deben estar declaradas y tener valor.
- El tipo del valor debe ser igual al del destino, con una excepción: un Entero se puede guardar en un Real y se convierte (`precio = 10;` con `precio Real` guarda `10.0`, rareza R10). Al revés no: un Real en un Entero es `Tipos incompatibles` (rareza R8).
- Una misma línea puede producir varios errores, en el orden del código.

**En ejecución:**

- Los literales y las copias de variable asignan el valor directamente.
- `Y` y `O` no evalúan el lado derecho si el izquierdo ya decide el resultado: `partes != 0 Y total / partes > 2` nunca divide por cero.
- Dos Enteros se comparan exactamente; un Entero con un Real, como Reales. Los Texto se comparan tal cual, distinguiendo mayúsculas.
- Una operación entre Enteros da un Entero, **división incluida**: `5 / 2` es `2` y `-7 / 2` es `-3`, porque se descartan los decimales (rareza R1).
- Si cualquiera de los lados es Real, el resultado es Real: `5 / 2.0` es `2.5`.
- Una operación entre Enteros guardada en un Real se convierte a Real: con `r Real`, `r = 7 / 2;` guarda `3.0`.
- Dividir por cero, entre Enteros o entre Reales, detiene el programa con `Error en línea N, columna C: División por cero`. La columna apunta al `/` (rareza R5).
- La variable destino tiene valor desde esa línea, aunque la línea tenga errores, para no producir más errores en las siguientes.

Casos: `02`–`04`, `10`, `12`, `14`–`17`, `30`, `34`, `35`, `38`, `40`–`42`, `44`, `51`, `52`, `54`.

### 4.5 Condicional

```
Si (<condición>) {
    ...
} Sino Si (<condición>) {
    ...
} Sino {
    ...
}
```

- Se ejecuta el primer bloque cuya condición sea `verdadero`; si ninguna lo es, el de `Sino`. Puede haber varios `Sino Si`, y tanto ellos como `Sino` son opcionales.
- La condición va entre paréntesis y debe ser de tipo Logico: `Si (n)` con `n Entero` es un error.
- La `{` va al final de la línea y el contenido empieza en la siguiente. `Sino` puede ir en la línea de la `}` o en la que sigue.
- Un bloque puede estar vacío o tener otros condicionales adentro.

**Variables y bloques:**

- Una variable declarada dentro de un bloque solo existe hasta que el bloque termina. Otro bloque puede declarar el mismo nombre, incluso con otro tipo.
- Dentro de un bloque no se puede volver a declarar una variable que ya existe afuera.
- Una variable de afuera tiene valor después del condicional solo si lo recibe **en todos los caminos**, incluido el `Sino`. Si lo recibe en algunos, usarla es `La variable 'x' puede no tener valor`.

Casos: `50`, `52`–`56`.

## 5. Catálogo de mensajes de error

`N` es el número de línea y `C` el de columna, los dos contados desde 1. La columna cuenta caracteres, así que una `ñ`, una letra con tilde o un tabulador cuentan como uno, y los espacios del inicio de la línea también cuentan.

| Mensaje | Cuándo | A qué apunta la columna |
|---|---|---|
| `Error sintáctico en línea N, columna C` | La línea no tiene la forma de ninguna instrucción, tiene un carácter no permitido, un texto sin cerrar, paréntesis desbalanceados, o `Mensaje.Texto` o `Captura` mal escritos | Al carácter o elemento que no se esperaba, o justo después del final de la línea si falta algo, como el `;` |
| `Error en línea N, columna C: La variable 'x' ya fue declarada` | Declaración repetida | Al nombre de la variable |
| `Error en línea N, columna C: Variable 'x' no definida` | Uso de una variable no declarada (captura, mensaje, asignación u operación) | A esa variable |
| `Error en línea N, columna C: La variable 'x' no tiene valor` | Uso de una variable declarada a la que todavía no se le asignó ni capturó nada | A esa variable |
| `Error en línea N, columna C: La variable 'x' puede no tener valor` | Uso de una variable que solo recibió valor en algunos caminos de un `Si` | A esa variable |
| `Error en línea N, columna C: La captura no corresponde al tipo 'T'` | `Captura.X()` distinto del tipo T de la variable | Al tipo dentro de `Captura.X()` |
| `Error en línea N, columna C: Tipos incompatibles` | Literal, variable u operación de otro tipo asignados al destino (salvo un Entero en un Real) | Al comienzo del valor asignado |
| `Error en línea N, columna C: No se puede usar Texto en operaciones matemáticas` | Texto entre comillas dentro de una operación | Al texto |
| `Error en línea N, columna C: No se puede usar Logico en operaciones matemáticas` | `verdadero`, `falso` o una comparación dentro de una operación matemática | Al comienzo de ese valor |
| `Error en línea N, columna C: 'x' es una palabra reservada` | Una palabra reservada usada como nombre de variable | A esa palabra |
| `Error en línea N, columna C: Variable 'x' incompatible en operación matemática` | Variable Texto o Logico dentro de una operación | A esa variable |
| `Error en línea N, columna C: No se puede asignar operación matemática a 'T'` | Operación asignada a una variable Texto o Logico | Al comienzo de la operación |
| `Error en línea N, columna C: No se puede comparar T con U` | Comparación de valores de tipos distintos, salvo Entero con Real | Al operador |
| `Error en línea N, columna C: '<' no sirve para comparar valores de tipo T` | `<`, `<=`, `>` o `>=` con Texto o Logico | Al operador |
| `Error en línea N, columna C: 'Y' necesita valores de tipo Logico, no T` | `Y`, `O` o `No` con un valor de otro tipo | A ese valor |
| `Error en línea N, columna C: La condición debe ser de tipo Logico, no T` | `Si` con una condición de otro tipo | Al comienzo de la condición |
| `Error en línea N, columna C: Falta '}' para cerrar este bloque` | El programa termina con un bloque abierto | A la `{` del bloque |
| `Error en línea N, columna C: '}' sin un bloque que cerrar` | Una `}` de más | A la `}` |
| `Error en línea N, columna C: Sino sin un Si antes` | `Sino` que no sigue a un bloque de `Si` | A `Sino` |
| `Error en línea N, columna C: Este Si ya tiene un Sino` | Un segundo `Sino`, o un `Sino Si` después del `Sino` | A `Sino` |

Ejemplos, con el caso `16`:

```
x Entero                 →  Error sintáctico en línea 1, columna 9   (falta el ;)
Mensaje.Texto();         →  Error sintáctico en línea 4, columna 15  (falta un argumento antes del ))
```

### Errores de ejecución

Estos errores aparecen al ejecutar, después de lo que el programa alcanzó a imprimir, y terminan el programa con código 1.

| Mensaje | Cuándo | A qué apunta la columna |
|---|---|---|
| `Error en línea N, columna C: División por cero` | Una división cuyo divisor vale 0 o 0.0 | Al `/` |
| `Error en línea N, columna C: No hay más datos para capturar` | Una `Captura` cuando la entrada ya se acabó | A la variable que se iba a capturar |

## 6. Modelo de ejecución

- Las variables son visibles desde su declaración hasta el final del bloque en que se declaran, o del programa si están fuera de todo bloque.
- Las instrucciones se ejecutan de arriba abajo. `Si` elige qué bloque se ejecuta; no hay ciclos.
- Las declaraciones no hacen nada en ejecución.
- Un Entero se guarda como entero de 64 bits y un Real como número de punto flotante de 64 bits.
- Una línea con error sintáctico que empieza con `nombre =` cuenta como asignación de `nombre`, para no producir errores de "no tiene valor" en las líneas siguientes. Por la misma razón, un `Si` o `Sino` con error sintáctico igual abre su bloque.

## 7. Rarezas

Cada fila es un comportamiento heredado del CLI en JavaScript que probablemente no es intencional.

- **mantenida**: se decidió conservarla.
- **corregida**: la versión en Go ya se comporta distinto que el CLI en JavaScript.

| # | Caso | Comportamiento heredado | Estado |
|---|---|---|---|
| R1 | `30` | `x Entero; x = 5 / 2;` guardaba `2.5` | **corregida**: da `2` |
| R2 | `31` | `ñame Entero;` se aceptaba, pero `ñame = 5;` y `año` eran error sintáctico | **corregida**: la `ñ` va en cualquier posición; las tildes siguen sin estar permitidas |
| R3 | `32` | `Mensaje.Texto("Hola, mundo");` era error porque se partía por la coma | **corregida** |
| R4 | `33` | Una variable declarada y nunca asignada se imprimía como `null` | **corregida**: es error de compilación |
| R5 | `34`, `40` | Números con formato de JavaScript: `10.0` → `10`, y dividir por cero daba `Infinity` o `NaN` | **corregida**: un Real siempre muestra decimales y dividir por cero es un error |
| R6 | `35` | Con variables `a` y `ab`, `r = a + ab;` hacía fallar el programa | **corregida** |
| R7 | `36` | `Captura.Entero()` con `abc` daba `NaN`; con `12abc` daba `12` | **corregida**: vuelve a pedir el dato |
| R8 | `42` | `e Entero; e = r * 3;` (con `r` Real) guardaba `4.5` en un Entero | **corregida** |
| R9 | `39` | `x  Entero;` y `y Entero ;` eran error por los espacios | **corregida** |
| R10 | `38` | `precio Real; precio = 10;` era `Tipos incompatibles` | **corregida**: un Entero se convierte a Real |
| R11 | `41` | Se podía declarar `verdadero Entero;`, y luego `x = verdadero;` usaba el literal, no la variable | **corregida**: son palabras reservadas |
| R12 | `44` | `**`, `%` y `<` funcionaban por usar `eval` | **corregida**: `**` y `%` son error; las comparaciones son parte del lenguaje, con sus tipos |
| R13 | `05` | Con entrada por tubería, el indicador `> ` no lleva salto de línea | mantenida: es lo normal en un CLI y no afecta el uso en la terminal |

## 8. Arquitectura

```
texto ──▶ lexer ──▶ tokens ──▶ parser ──▶ AST ──▶ checker ──────────▶ interpreter
                                                  (tabla de símbolos,    (Captura, Mensaje,
                                                   tipos, diagnósticos)   operaciones)
```

El lexer y el parser trabajan línea por línea. `compiler` arma con esas líneas los bloques, pasa el árbol completo al checker y junta los diagnósticos.

| Paquete | Responsabilidad |
|---|---|
| `main.go` (raíz) | Argumentos, lectura del archivo y código de salida |
| `internal/token` | Tipos de token y posición (línea, columna) |
| `internal/lexer` | Texto de una línea → tokens |
| `internal/ast` | Sentencias y expresiones del árbol de sintaxis |
| `internal/parser` | Tokens → sentencia, por descenso recursivo |
| `internal/diag` | Diagnósticos y su texto en español |
| `internal/checker` | Tabla de símbolos y reglas de tipos |
| `internal/compiler` | Une lexer, parser y checker |
| `internal/interpreter` | Ejecuta el programa. `numbers.go` valida los datos capturados e imprime los números |

## 9. Diferencias con el CLI en JavaScript

Además de las rarezas corregidas (todas salvo R13), estas diferencias vienen de usar un parser en lugar de expresiones regulares. Ningún caso de prueba de la versión en JavaScript las cubría:

- Los errores léxicos y sintácticos de una línea se detectan antes que los semánticos. Con `y` sin declarar, `y = "abc;` es `Error sintáctico` (antes era `Variable 'y' no definida`).
- En `Mensaje.Texto`, un argumento que no es texto ni nombre de variable (por ejemplo `5`) es `Error sintáctico` (antes era `Variable '5' no definida`).
- `x = Captura;` es `Error sintáctico`, igual que cualquier uso de `Captura` fuera de `x = Captura.Tipo();`.
- Si el archivo no se puede leer, el CLI lo explica en la salida de error en lugar de fallar con un error de Node.
- Existen `--help` y `--version`.
- Los mensajes de error indican la columna además de la línea.

## 10. Pruebas

```bash
go test ./...                                                    # todas las pruebas
go test . -update                                                # regenera los .expected tras un cambio intencional
go test -run '^$' -fuzz=FuzzCompile -fuzztime=60s ./internal/compiler   # busca entradas que rompan el compilador
```

Cada caso de `testdata/cases/` tiene:

- `NN-nombre.pqek`: el programa;
- `NN-nombre.input`: lo que se escribe por teclado, una línea por `Captura` (opcional);
- `NN-nombre.expected`: la salida estándar esperada, seguida de `--- exit code: N`.
