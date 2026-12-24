<p align="center">
  <img src="docs/assets/banner.svg" alt="Costeñol: un lenguaje de programación con sabor costeño" width="100%">
</p>

<p align="center">
  <a href="https://github.com/HeymerDev/costenol/actions/workflows/ci.yml"><img src="https://github.com/HeymerDev/costenol/actions/workflows/ci.yml/badge.svg" alt="Estado de las pruebas"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.22 o superior"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licencia-MIT-2aa1a8" alt="Licencia MIT"></a>
  <img src="https://img.shields.io/badge/archivos-.pqek-a277ff" alt="Extensión .pqek">
</p>

<p align="center">
  <b>Costeñol</b> es un lenguaje de programación experimental inspirado en la cultura costeña colombiana.<br>
  Sus palabras están en español, sus errores también, y viene con su propio compilador e intérprete escritos en Go.
</p>

<p align="center">
  <img src="docs/assets/demo.svg" alt="Un programa de Costeñol que pide nombre y edad, y su ejecución en la terminal" width="100%">
</p>

---

## Pruébalo en un minuto

Necesitas [Go](https://go.dev/dl/) 1.22 o superior.

```bash
git clone https://github.com/HeymerDev/costenol.git
cd costenol
go run . examples/saludo.pqek
```

El programa te pregunta tu nombre y tu edad, y te responde.

## Instalación

| Opción | Cómo |
|---|---|
| Con Go | `go install github.com/HeymerDev/costenol/v2@latest` |
| Sin Go | Descarga el ejecutable para Windows, Linux o macOS desde [Releases](https://github.com/HeymerDev/costenol/releases) y ponlo en una carpeta de tu `PATH` |
| Desde el código | `go build` dentro del repositorio |

Con `go install`, el ejecutable queda en la carpeta `bin` de Go (la que muestra `go env GOPATH`), que debe estar en tu `PATH`.

```bash
costenol archivo.pqek           # compila y ejecuta un programa
costenol --check archivo.pqek   # revisa los errores sin ejecutarlo
costenol --help                 # muestra la ayuda
costenol --version              # muestra la versión
```

---

## El lenguaje en cinco minutos

Los programas se guardan en archivos `.pqek`. Cada línea es una instrucción y termina en `;`.

### Tipos de datos

| Tipo | Guarda | Ejemplo |
|---|---|---|
| `Entero` | Números enteros | `18` |
| `Real` | Números con decimales | `10.5` |
| `Texto` | Cadenas de texto | `"Hola"` |
| `Logico` | Verdadero o falso | `verdadero`, `falso` |

### Las seis instrucciones

| Instrucción | Para qué sirve | Ejemplo |
|---|---|---|
| Declaración | Crear una variable con su tipo | `edad Entero;` |
| Asignación | Darle un valor | `nombre = "Heymer";` |
| Operación | Calcular con `+ - * /` y paréntesis | `precio = (precio + 2.5) * 2;` |
| Captura | Leer lo que escribe el usuario (si no es un número válido, vuelve a preguntar) | `edad = Captura.Entero();` |
| Condicional | Elegir qué ejecutar | `Si (edad >= 18) {` |
| Mensaje | Mostrar textos y variables | `Mensaje.Texto("Tienes ", edad, " años");` |

Los nombres de variable usan letras, `ñ` y números (`año`, `num1`), y no pueden ser palabras del lenguaje como `Mensaje`, `Entero` o `verdadero`. Un `Entero` se puede guardar en un `Real`: `precio = 10;` guarda `10.0`.

Entre dos `Entero`, la división descarta los decimales (`7 / 2` da `3`); con un `Real` de por medio da decimales (`7 / 2.0` da `3.5`). Dividir por cero detiene el programa con un error.

### Condicionales

```pqek
Si (edad < 0 O edad > 120) {
    Mensaje.Texto("Esa edad no existe");
} Sino Si (edad >= 18 Y tieneCedula) {
    Mensaje.Texto("Puedes votar");
} Sino {
    Mensaje.Texto("Todavía no puedes votar");
}
```

Las comparaciones son `==`, `!=`, `<`, `<=`, `>` y `>=`, y se combinan con `Y`, `O` y `No`. Si una variable solo recibe valor en algunos caminos, usarla después es un error al compilar.

### Un programa completo

La calculadora de [`examples/calculadora.pqek`](examples/calculadora.pqek):

```pqek
a Real;
b Real;
resultado Real;

Mensaje.Texto("Escribe el primer número:");
a = Captura.Real();
Mensaje.Texto("Escribe el segundo número:");
b = Captura.Real();

resultado = a + b;
Mensaje.Texto("Suma: ", resultado);
resultado = a / b;
Mensaje.Texto("División: ", resultado);
```

### Errores que se entienden

Antes de ejecutar nada, el compilador revisa el programa completo y muestra **todos** los errores, cada uno con su línea y su columna:

<p align="center">
  <img src="docs/assets/errores.svg" alt="Un programa con cuatro errores y los mensajes que muestra el compilador" width="80%">
</p>

Revisa variables no declaradas o repetidas, variables usadas antes de tener valor, palabras reservadas usadas como nombre, tipos que no coinciden, `Texto` o `Logico` dentro de operaciones, textos sin cerrar, paréntesis desbalanceados y errores de sintaxis.

La descripción completa del lenguaje, con todos sus detalles y rarezas conocidas, está en la **[especificación](docs/spec.md)**.

---

## Ejemplos

| Archivo | Qué hace |
|---|---|
| [`saludo.pqek`](examples/saludo.pqek) | Pregunta tu nombre y tu edad, y calcula la del próximo año |
| [`calculadora.pqek`](examples/calculadora.pqek) | Suma, resta, multiplica y divide dos números |
| [`edad.pqek`](examples/edad.pqek) | Usa condicionales para decir si puedes votar |
| [`hola.pqek`](examples/hola.pqek) | Suma dos enteros que escribes |

```bash
go run . examples/calculadora.pqek
```

## Extensión de VS Code

En [`editors/vscode`](editors/vscode) hay una extensión con colores, errores subrayados mientras escribes, un botón ▶ para ejecutar y snippets. Su [README](editors/vscode/README.md) explica cómo probarla e instalarla.

## Cómo funciona

```mermaid
flowchart LR
    A["programa .pqek"] --> B["lexer<br/><i>texto → tokens</i>"]
    B --> C["parser<br/><i>tokens → árbol</i>"]
    C --> D["checker<br/><i>variables y tipos</i>"]
    D -->|sin errores| E["intérprete<br/><i>ejecuta</i>"]
    D -->|con errores| F["mensajes de error"]
```

Cada etapa es un paquete de Go dentro de [`internal/`](internal), con sus propias pruebas.

| Carpeta | Contenido |
|---|---|
| [`main.go`](main.go) | El comando `costenol` |
| [`internal/lexer`](internal/lexer), [`parser`](internal/parser), [`ast`](internal/ast) | Análisis léxico y sintáctico |
| [`internal/checker`](internal/checker), [`diag`](internal/diag) | Validación de variables y tipos, y mensajes de error |
| [`internal/compiler`](internal/compiler) | Une las etapas anteriores |
| [`internal/interpreter`](internal/interpreter) | Ejecuta el programa |
| [`testdata/cases`](testdata/cases) | 40 programas de prueba con su salida esperada |
| [`examples`](examples) | Programas de ejemplo |
| [`docs/spec.md`](docs/spec.md) | Especificación del lenguaje |
| [`editors/vscode`](editors/vscode) | Extensión de VS Code |
| [`tools/screenshots`](tools/screenshots) | Generador de las capturas de este README |

El código está en inglés; lo que está en español es el lenguaje Costeñol y sus mensajes.

## Desarrollo

```bash
go test ./...                    # todas las pruebas
go test . -update                # regenera las salidas esperadas tras un cambio intencional
go vet ./...
gofmt -l .
go test -run '^$' -fuzz=FuzzCompile -fuzztime=60s ./internal/compiler   # busca entradas que rompan el compilador
go run ./tools/screenshots       # regenera las capturas del README
```

Las capturas de este README (`docs/assets/demo.svg` y `errores.svg`) salen de ejecutar programas reales. Si cambias `examples/saludo.pqek`, `tools/screenshots/errores.pqek` o los mensajes del lenguaje, `go test ./...` avisa que están desactualizadas y `go run ./tools/screenshots` las vuelve a generar.

---

## Hoja de ruta

- **Lenguaje:** ciclos, funciones y arreglos.
- **Decisiones pendientes:** qué hacer con las rarezas heredadas de la primera versión ([sección 7 de la especificación](docs/spec.md#7-rarezas)).
- **Compilador:** compilar a WebAssembly.
- **Herramientas:** volver a conectar la IDE web de la primera versión (guardada en el tag [`js-v1.0.2`](https://github.com/HeymerDev/costenol/tree/js-v1.0.2)).

## Licencia

[MIT](LICENSE) © Heymer Meza

Proyecto educativo para aprender sobre compiladores, análisis léxico y sintáctico, intérpretes, diseño de lenguajes y herramientas de desarrollo.
