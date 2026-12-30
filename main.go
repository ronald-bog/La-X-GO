// Punto de entrada de la aplicacion "La X" (migracion a Go).
//
// Abre https://www.laxmasmusica.com/ en una ventana nativa fija de 500x500 px,
// identificada como "La X", con el logo.svg como icono de ventana y favicon, e
// inyecta un control de volumen propio inicializado en 20.
package main

import (
	"encoding/base64"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/webview/webview_go"
)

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

// logoSVG contiene los bytes del logo de marca (logo.svg original), decodificados
// del recurso embebido en assets.go. Se usa como favicon de la ventana.
var logoSVG []byte

// logoPNG contiene los bytes del logo PNG (derivado fiel de logo.svg).
var logoPNG []byte

func init() {
	var err error
	logoSVG, err = base64.StdEncoding.DecodeString(logoSVGB64)
	if err != nil {
		log.Fatalf("no se pudo decodificar el logo embebido: %v", err)
	}
	logoPNG, err = base64.StdEncoding.DecodeString(logoPNGB64)
	if err != nil {
		log.Fatalf("no se pudo decodificar el logo PNG embebido: %v", err)
	}
}

// logFileWriter abre un archivo de log junto al ejecutable.
func logFileWriter() *os.File {
	exeDir, err := os.Executable()
	if err != nil {
		exeDir = os.Args[0]
	}
	dir := filepath.Dir(exeDir)
	logPath := filepath.Join(dir, logFileName)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil
	}
	return f
}

// ensureWebView2Runtime verifica si el runtime WebView2 esta disponible.
// Primero busca webview2loader.dll junto al ejecutable (autocontenido), luego
// en las rutas estandar del sistema. Si no lo encuentra, instala usando
// WebView2Installer.exe embebido junto al ejecutable.
func ensureWebView2Runtime() {
	if runtime.GOOS != "windows" {
		return
	}

	logf := logFileWriter()
	if logf != nil {
		defer logf.Close()
		log.SetOutput(logf)
	}

	// 1. Buscar el loader junto al ejecutable (autocontenido)
	exeDir, err := os.Executable()
	if err != nil {
		log.Printf("no se pudo determinar el directorio del ejecutable: %v", err)
		return
	}
	loaderAlLado := filepath.Join(filepath.Dir(exeDir), webview2LoaderDll)
	if _, err := os.Stat(loaderAlLado); err == nil {
		log.Printf("WebView2 loader encontrado junto al ejecutable: %s", loaderAlLado)
		return
	}

	// 2. Buscar en rutas estandar del sistema (puede estar en subcarpeta de version)
	rutasBase := []string{
		`C:\Program Files (x86)\Microsoft\EdgeWebView\Application`,
		`C:\Program Files\Microsoft\EdgeWebView\Application`,
		`C:\Users\` + os.Getenv("USERNAME") + `\AppData\Local\Microsoft\EdgeWebView\Application`,
	}

	instalado := false
	var rutaEncontrada string
	for _, base := range rutasBase {
		if _, err := os.Stat(base); os.IsNotExist(err) {
			continue
		}
		entradas, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entradas {
			if e.Name() == webview2LoaderDll {
				instalado = true
				rutaEncontrada = filepath.Join(base, e.Name())
				break
			}
			if e.IsDir() {
				if _, err := os.Stat(filepath.Join(base, e.Name(), webview2LoaderDll)); err == nil {
					instalado = true
					rutaEncontrada = filepath.Join(base, e.Name(), webview2LoaderDll)
					break
				}
			}
		}
		if instalado {
			break
		}
	}

	if instalado {
		log.Printf("WebView2 Runtime detectado en: %s", rutaEncontrada)
		if err := copyFile(rutaEncontrada, loaderAlLado); err != nil {
			log.Printf("no se pudo copiar el loader junto al ejecutable: %v", err)
		}
		return
	}

	// 3. No detectado: intentar instalar con el instalador embebido
	log.Printf("WebView2 Runtime no detectado; buscando instalador junto al ejecutable...")

	instaladorPath := filepath.Join(filepath.Dir(exeDir), webview2Installer)

	if _, err := os.Stat(instaladorPath); os.IsNotExist(err) {
		log.Printf("no se encontro %s junto al ejecutable; WebView2 Runtime es requerido", webview2Installer)
		return
	}

	log.Printf("instalando WebView2 Runtime (esto puede tomar un minuto)...")
	cmd := exec.Command(instaladorPath, "/silent", "/install")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil

	if err := cmd.Run(); err != nil {
		log.Printf("no se pudo instalar WebView2 Runtime: %v", err)
		return
	}
	log.Printf("WebView2 Runtime instalado correctamente")

	for _, base := range rutasBase {
		if _, err := os.Stat(base); os.IsNotExist(err) {
			continue
		}
		entradas, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entradas {
			if e.IsDir() {
				candidato := filepath.Join(base, e.Name(), webview2LoaderDll)
				if _, err := os.Stat(candidato); err == nil {
					if err := copyFile(candidato, loaderAlLado); err == nil {
						log.Printf("loader copiado junto al ejecutable: %s", loaderAlLado)
					}
					return
				}
			}
		}
	}
}

// copyFile copia un archivo de origen a destino.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

// runWindowsVolumeScript ejecuta el script de volumen de Windows tras el
// retraso configurado. Solo se ejecuta en Windows y no bloquea la UI.
func runWindowsVolumeScript() {
	if runtime.GOOS != "windows" {
		return
	}

	logf := logFileWriter()
	if logf != nil {
		defer logf.Close()
		log.SetOutput(logf)
	}

	time.Sleep(volumeScriptDelay)

	log.Printf("ejecutando script de volumen: %s", volumeScriptPath)

	if _, err := os.Stat(volumeScriptPath); os.IsNotExist(err) {
		log.Printf("el script de volumen no existe: %s", volumeScriptPath)
		return
	}

	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		log.Printf("no se encontro powershell.exe: %v", err)
		return
	}

	cmd := exec.Command(powershell,
		"-NoProfile",
		"-NonInteractive",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-File", volumeScriptPath,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil

	if err := cmd.Start(); err != nil {
		log.Printf("no se pudo ejecutar el script de volumen de Windows: %v", err)
		return
	}
	log.Printf("script de volumen iniciado (PID %d)", cmd.Process.Pid)

	if err := cmd.Process.Release(); err != nil {
		log.Printf("no se pudo liberar el proceso del script de volumen: %v", err)
	}
}

// volumeControlJS es el control de volumen inyectado en la pagina.
// Es el puerto a JavaScript del control original (volume-control.js) de la
// version Electron. Se ejecuta una vez el DOM esta listo.
const volumeControlJS = `window.installVolumeControl = function() {
  if (document.getElementById('la-x-volume-control')) {
    return;
  }

  var control = document.createElement('div');
  control.id = 'la-x-volume-control';
  control.setAttribute('role', 'group');
  control.setAttribute('aria-label', 'Control de volumen');
  control.style.cssText = [
    'position:fixed',
    'top:75px',
    'left:12px',
    'z-index:2147483647',
    'display:flex',
    'align-items:center',
    'gap:8px',
    'padding:9px 12px',
    'border-radius:8px',
    'background:rgba(20,20,20,.92)',
    'color:#fff',
    'font:14px Arial,sans-serif',
    'box-shadow:0 2px 8px rgba(0,0,0,.35)'
  ].join(';');

  var label = document.createElement('label');
  label.htmlFor = 'la-x-volume-slider';
  label.textContent = 'Volumen';

  var stream = window.stream;
  var fixedVolume = Number(window.laXVolume && window.laXVolume.fixedVolume) || 100;
  var getBrowserVolume = function(volume) {
    return Math.max(0, Math.min(1, volume / fixedVolume));
  };

  var slider = document.createElement('input');
  slider.id = 'la-x-volume-slider';
  slider.type = 'range';
  slider.min = '0';
  slider.max = String(fixedVolume);
  slider.step = '1';
  slider.value = '20';
  slider.style.cssText = 'width:120px;accent-color:#ff0066;cursor:pointer';
  slider.setAttribute('aria-label', 'Volumen de la emisora');
  slider.setAttribute('title', 'Volumen de la emisora');

  var valueLabel = document.createElement('output');
  valueLabel.htmlFor = slider.id;
  valueLabel.textContent = '100%';
  valueLabel.style.minWidth = '32px';
  valueLabel.style.textAlign = 'right';

  if (stream && typeof stream.volume === 'function' && !stream.__laXVolumeControlInstalled) {
    var originalVolume = stream.volume;
    Object.defineProperty(stream, '__laXVolumeControlInstalled', { value: true });
    stream.volume = function(volume, soundId) {
      if (typeof volume === 'number') {
        var minimum = Number(slider.min);
        var maximum = Number(slider.max);
        var range = maximum - minimum;
        var sliderValue = Number(slider.value);
        volume = range > 0 ? getBrowserVolume(sliderValue - minimum) : 0;
      }
      return originalVolume.call(this, volume, soundId);
    };
  }

  var applyBrowserVolume = function(volume) {
    var browserVolume = getBrowserVolume(volume);
    var siteSlider = document.getElementById('rangoVolumen');
    if (siteSlider) {
      siteSlider.value = String(Math.round(browserVolume * 100));
      siteSlider.dispatchEvent(new Event('input', { bubbles: true }));
    }
    if (stream && typeof stream.volume === 'function') {
      stream.volume(browserVolume);
    }
  };

  slider.addEventListener('input', function() {
    valueLabel.textContent = slider.value + '%';
    applyBrowserVolume(Number(slider.value));
  });

  control.appendChild(label);
  control.appendChild(slider);
  control.appendChild(valueLabel);
  (document.body || document.documentElement).appendChild(control);

  applyBrowserVolume(Number(slider.value));
};`

// bootTemplate es el JavaScript que se inyecta al cargar la pagina.
// Define la API de volumen, pone el favicon, bloquea la navegacion externa y
// arranca el control de volumen cuando el DOM esta listo.
const bootTemplate = `(function() {
  window.laXVolume = { fixedVolume: 20 };

  try {
    var link = document.querySelector('link[rel~="icon"]');
    if (!link) {
      link = document.createElement('link');
      link.rel = 'icon';
      document.head.appendChild(link);
    }
    link.type = 'image/svg+xml';
    link.href = 'data:image/svg+xml;base64,__LOGO_SVG_BASE64__';
  } catch (e) {}

  var LAX_ORIGIN = '__STATION_ORIGIN__';
  function isStationUrl(url) {
    try {
      var destination = new URL(url);
      return destination.protocol === 'https:' && destination.origin === LAX_ORIGIN;
    } catch {
      return false;
    }
  }

  window.open = function() { return null; };
  var origAssign = location.assign.bind(location);
  var origReplace = location.replace.bind(location);
  location.assign = function(url) {
    if (!isStationUrl(url)) { return; }
    origAssign(url);
  };
  location.replace = function(url) {
    if (!isStationUrl(url)) { return; }
    origReplace(url);
  };
  document.addEventListener('click', function(event) {
    var anchor = event.target.closest('a');
    if (!anchor) { return; }
    var href = anchor.href;
    if (href && !isStationUrl(href)) {
      event.preventDefault();
      event.stopImmediatePropagation();
    }
  }, true);

  var runVolume = function() { __VOLUME_CONTROL_JS__ if (window.installVolumeControl) { window.installVolumeControl(); } };
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', runVolume);
    window.addEventListener('load', runVolume);
  } else {
    runVolume();
  }
})();`

func buildBootJS(logoSVGBase64 string) string {
	boot := bootTemplate
	boot = strings.ReplaceAll(boot, "__LOGO_SVG_BASE64__", logoSVGBase64)
	boot = strings.ReplaceAll(boot, "__STATION_ORIGIN__", stationOrigin)
	boot = strings.ReplaceAll(boot, "__VOLUME_CONTROL_JS__", volumeControlJS)
	return boot
}

func main() {
	logf := logFileWriter()
	if logf != nil {
		defer logf.Close()
		log.SetOutput(logf)
	}
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[la-x] ")

	log.Printf("iniciando aplicacion La X")

	// Asegurar que WebView2 Runtime este instalado (autocontenido).
	ensureWebView2Runtime()

	// Ejecutar el script de volumen de Windows tras el retraso configurado,
	// sin bloquear la interfaz.
	go runWindowsVolumeScript()

	bootJS := buildBootJS(base64.StdEncoding.EncodeToString(logoSVG))

	w := webview.New(false)
	defer w.Destroy()

	w.SetTitle(appTitle)
	w.SetSize(windowWidth, windowHeight, webview.HintFixed)

	// Establecer el icono de la ventana en el hilo de UI, despues de que
	// WebView2 haya creado la ventana nativa.
	w.Dispatch(func() {
		if err := setWindowIcon(w.Window()); err != nil {
			log.Printf("no se pudo asignar el icono de la ventana: %v", err)
		}
	})

	w.Init(bootJS)
	w.Navigate(stationURL)

	log.Printf("abriendo %s", stationURL)
	w.Run()
	log.Println("aplicacion terminada")
}
