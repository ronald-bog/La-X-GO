# 📻 La X — Reproductor de Escritorio (Migración a Go)

> Aplicación de escritorio nativa para **Windows** que abre **La X Más Música 103.9 FM Bogotá** en una ventana dedicada de 500 × 500 px, con control de volumen integrado, detección automática en el mezclador de sonido de Windows e instalación silenciosa de WebView2 Runtime.

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows](https://img.shields.io/badge/Windows-10%2F11-0078D6?logo=windows&logoColor=white)](https://www.microsoft.com/windows)
[![WebView2](https://img.shields.io/badge/WebView2-Nativo-0078D4?logo=microsoft-edge&logoColor=white)](https://developer.microsoft.com/microsoft-edge/webview2/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Estado](https://img.shields.io/badge/Estado-Estable-brightgreen)]()

---

## 📑 Índice

- [Acerca del proyecto](#-acerca-del-proyecto)
- ✨ Características
- 🖼️ Capturas de pantalla
- 📋 Requisitos del sistema
- 🚀 Inicio rápido
- 🛠️ Compilar desde el código fuente
- 📁 Estructura del proyecto
- ⚖️ Diferencias respecto a la versión Electron original
- ⚙️ Configuración y personalización
- 🛠️ Solución de problemas
- 📄 Licencia
- ⚠️ Descargo de responsabilidad
- 🤝 Contribuciones

---

## 🎙️ Acerca del proyecto

**La X** es el puerto de la aplicación original (construida con Electron) a **Go**, utilizando una ventana nativa **WebView2** en Windows en lugar de Chromium embebido.

El resultado es un ejecutable autocontenido y liviano que no requiere que el usuario instale Node.js, Electron ni nada más: al iniciarse, si no detecta WebView2 Runtime, lo instala automáticamente de forma silenciosa usando el instalador embebido junto al ejecutable.

La aplicación abre el sitio oficial `https://www.laxmasmusica.com/` en una ventana fija titulada **"La X"**, usa el `logo.svg` como favicon e ícono de ventana, e inyecta un control de volumen propio sobre la página del emisor.

---

## ✨ Características

| Característica | Descripción |
|---|---|
| 🪟 **Ventana nativa WebView2** | Motor de renderizado nativo de Windows (Edge), sin Electron ni Chromium embebido. |
| 📦 **Autocontenido** | Incluye `WebView2Installer.exe` y `webview2loader.dll` junto al ejecutable. |
| 🔧 **Instalación automática** | Si WebView2 Runtime no está presente, se instala silenciosamente al iniciar. |
| 🔊 **Control de volumen inyectado** | Control propio sobre la página con valor inicial y script de volúmenes de Windows. |
| 🔇 **Mezclador de Windows** | Aparece como "La X" en el mezclador de volumen del sistema. |
| 🧱 **Ventana fija 500 × 500 px** | No redimensionable, siempre del mismo tamaño. |
| 🪵 **Registro de eventos** | Genera `lax.log` junto al ejecutable para diagnóstico. |
| ⚡ **Sin dependencias de usuario** | No requiere Node.js, npm, Electron ni instalación previa. |

---

## 🖼️ Capturas de pantalla

> Puedes añadir capturas de la aplicación aquí. Coloca las imágenes en una carpeta `assets/screenshots/` y referencia las rutas relativas.

<!--
```text
Ventana principal de La X (500 × 500 px)
+--------------------------------------------------+
|  La X                                            |
|                                                  |
|  [ sitio web de La X Más Música 103.9 FM ]       |
|                                                  |
|  🔊 Volumen: [========>   ] 100%                 |
+--------------------------------------------------+
```
-->

---

## 📋 Requisitos del sistema

- **Sistema operativo:** Windows 10 o Windows 11 (64 bits).
- **WebView2 Runtime:** se instala automáticamente si no está presente (no es necesario instalar nada por separado).
- **Para compilar desde código fuente:** Go 1.27.5+, un compilador C/C++ (CGO) y MinGW (para `windres`).

---

## 🚀 Inicio rápido

El ejecutable está autocontenido; no requiere instalación previa:

```powershell
# Ejecutar la aplicación
.\LaX.exe
```

**¿Qué ocurre al iniciarse?**

1. Si WebView2 Runtime no está instalado, se instala automáticamente en segundo plano (modo silencioso).
2. Se abre `https://www.laxmasmusica.com/` en una ventana de 500 × 500 px titulada **La X**.
3. El logo de `logo.svg` se usa como favicon e ícono de ventana.
4. Aparece el control de volumen inyectado sobre la página.
5. Dos segundos después de abrir, se ejecuta `C:\scripts\Set-AppVolumes.ps1` (solo Windows, sin bloquear la interfaz).
6. En el mezclador de volumen de Windows, la aplicación aparece como **La X**.

---

## 🛠️ Compilar desde el código fuente

Si quieres compilar el ejecutable tú mismo:

### Prerrequisitos

- [Go](https://go.dev/dl/) 1.27.5 o superior.
- MinGW con `windres` (para compilar el recurso de Windows `app.rc` → `app.syso`).
- CGO habilitado (`CGO_ENABLED=1`).

### Pasos de compilación

```powershell
# Clonar el repositorio
git clone https://github.com/TU_USUARIO/music-la-x-go.git
cd music-la-x-go

# Habilitar CGO
$env:CGO_ENABLED = "1"

# Compilar el recurso de Windows (requiere windres de MinGW)
x86_64-w64-mingw32-windres.exe app.rc -O coff -o app.syso

# Compilar el ejecutable (sin consola, optimizado)
go build -o LaX.exe -ldflags "-H=windowsgui -s -w" .
```

### Script de reconstrucción (PowerShell)

El repositorio incluye `rebuild.ps1`, que configura el entorno y compila en un solo paso:

```powershell
.\rebuild.ps1
```

> **Nota:** El script asume que MinGW/LLVM-MinGW está instalado en la ruta indicada en el archivo. Ajusta la ruta de `PATH` si tu entorno la tiene en otro lugar.

---

## 📁 Estructura del proyecto

```
music-la-x-go/
├── LaX.exe                # Ejecutable autocontenido (compilado, listo para usar)
├── WebView2Installer.exe  # Instalador de WebView2 Runtime (embebido)
├── webview2loader.dll     # Loader de WebView2 (embebido)
├── main.go                # Punto de entrada: ventana, navegación, JS, volumen, WebView2
├── icon_windows.go        # Asignación del ícono de ventana (Win32)
├── assets.go              # Recursos embebidos (logo.svg, logo.png, app.ico como literales Base64)
├── app.rc                 # Recurso de versión e ícono del ejecutable (Windows)
├── app.syso               # Recurso compilado (generado desde app.rc)
├── app.ico                # Ícono del ejecutable (generado desde logo.svg)
├── go.mod                 # Módulo Go y dependencias
├── go.sum
├── rebuild.ps1            # Script de reconstrucción para Windows (PowerShell)
├── logo.svg               # Marca original (referencia)
├── lax.svg                # Copia del logo original (referencia)
├── logo.png               # Marca usada como favicon (derivado de logo.svg)
├── lax.log                # Registro de eventos (generado en tiempo de ejecución)
└── README.md
```

---

## ⚖️ Diferencias respecto a la versión Electron original

| Aspecto | Electron (original) | Go (esta migración) |
|---|---|---|
| Motor de renderizado | Chromium (Electron) | WebView2 nativo de Windows |
| Ejecutable | Extrae recursos temporalmente | Único archivo, autocontenido |
| Dependencias de usuario | Node.js + Electron | Ninguno (WebView2 se instala automáticamente) |
| Ventana | 500 × 500, no redimensionable | 500 × 500, no redimensionable |
| Volumen | Control inyectado (20) + mezclador | Control inyectado + mezclador de Windows |
| Script de volumen | 5 segundos tras abrir | 2 segundos tras abrir |
| WebView2 Runtime | No aplica | Instalación automática si no está presente |

---

## ⚙️ Configuración y personalización

La configuración principal se encuentra en `main.go` mediante constantes:

```go
const (
    stationURL        = "https://www.laxmasmusica.com/"
    stationOrigin     = "https://www.laxmasmusica.com"
    appTitle          = "La X"
    windowWidth       = 500
    windowHeight      = 500
    volumeScriptPath  = `C:\scripts\Set-AppVolumes.ps1`
    volumeScriptDelay = 2 * time.Second
    webview2Installer = "WebView2Installer.exe"
    webview2LoaderDll = "webview2loader.dll"
    logFileName       = "lax.log"
)
```

| Constante | Propósito |
|---|---|
| `stationURL` | URL del sitio de la emisora que se abre en la ventana. |
| `appTitle` | Título de la ventana y nombre en el mezclador de Windows. |
| `windowWidth` / `windowHeight` | Dimensiones fijas de la ventana (px). |
| `volumeScriptPath` | Ruta al script de PowerShell para ajustar volúmenes de aplicación. |
| `volumeScriptDelay` | Retraso antes de ejecutar el script de volumen (segundos). |
| `logFileName` | Nombre del archivo de registro generado junto al ejecutable. |

---

## 🛠️ Solución de problemas

| Problema | Posible causa | Solución |
|---|---|---|
| La ventana no se abre | WebView2 Runtime no instalado | Ejecutar `WebView2Installer.exe /silent /install` o volver a iniciar la app. |
| No se oye audio | Script de volumen no encontrado | Verificar que exista `C:\scripts\Set-AppVolumes.ps1`. |
| El ícono de la ventana no se muestra | Recurso `app.syso` no compilado | Regenerar con `windres app.rc -O coff -o app.syso` y recompilar. |
| Error de compilación CGO | MinGW o GCC no encontrados | Instalar MinGW y agregar `windres` al `PATH`. |
| La app aparece sin nombre en el mezclador | `app.rc` sin `FileDescription` | Revisar que `app.rc` contenga `FileDescription="La X"`. |

Los registros se escriben en `lax.log` junto al ejecutable. Úsalo para diagnosticar fallos de arranque o de WebView2.

---

## 📄 Licencia

Este proyecto está bajo la Licencia MIT. Consulta el archivo [`LICENSE`](LICENSE) para más información.

---

## ⚠️ Descargo de responsabilidad

Esta es una aplicación **no oficial** desarrollada por terceros. No está afiliada, patrocinada ni respaldada por **La X Más Música 103.9 FM Bogotá** ni por sus propietarios. El reproductor simplemente abre el sitio oficial de la emisora en una ventana dedicada. Todos los derechos de marca, logos y contenido pertenecen a sus respectivos titulares.

---

## 🤝 Contribuciones

Las contribuciones son bienvenidas. Si deseas mejorar este proyecto:

1. Haz un **fork** del repositorio.
2. Crea una rama (`git checkout -b feature/mejora`).
3. Realiza tus cambios y commitea (`git commit -m "feat: describir mejora"`).
4. Sube tu rama (`git push origin feature/mejora`).
5. Abre un **Pull Request**.

Por favor, lee el archivo [`CONTRIBUTING.md`](CONTRIBUTING.md) si existe para conocer las reglas de estilo y flujo de trabajo.

---

<div align="center">
  <b>Desarrollado con ❤️ en Go para Windows</b>
</div>
