# Costeñol para Visual Studio Code

Soporte para [Costeñol](https://github.com/HeymerDev/costenol), un lenguaje de programación en español con sabor costeño.

- **Colores** y sangría automática para los archivos `.pqek`.
- **Errores mientras escribes**, subrayados en el lugar exacto y sin ejecutar el programa.
- **Botón ▶ para ejecutar** (o `Ctrl+F5`). El programa corre en la terminal, así que puedes responder a `Captura`.
- **Snippets:** escribe `var`, `mensaje`, `mensajevar`, `captura`, `preguntar`, `si` o `sino` y presiona `Tab`.

## Requisitos

Los colores y los snippets funcionan solos. Para ver los errores y ejecutar programas necesitas `costenol` **2.2 o superior**:

```bash
go install github.com/HeymerDev/costenol/v2@latest
```

También puedes descargar el ejecutable desde [Releases](https://github.com/HeymerDev/costenol/releases) y ponerlo en una carpeta de tu `PATH`.

## Configuración

| Opción | Para qué sirve |
|---|---|
| `costenol.path` | Ruta del ejecutable `costenol`, si no está en tu `PATH` |

## Desarrollo

La extensión no tiene dependencias ni pasos de compilación. Desde la raíz del repositorio:

```bash
code --extensionDevelopmentPath="$PWD/editors/vscode" examples   # probarla sin instalarla
cd editors/vscode
npm test                                                         # pruebas rápidas, sin VS Code
npm run package                                                  # crea costenol-0.1.0.vsix
code --install-extension costenol-0.1.0.vsix                     # instalarla
```

`test/integration.js` la prueba dentro de un VS Code real. Se ejecuta con `code --extensionDevelopmentPath=... --extensionTestsPath=.../test/integration.js`, usando rutas absolutas y un perfil aparte (`--user-data-dir`), con las variables `COSTENOL_BIN` y `COSTENOL_REPORT` que describe el archivo.
