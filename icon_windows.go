//go:build windows

package main

import (
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// appIcon contiene los bytes del ICO de ventana, decodificados del recurso
// embebido en assets.go.
var appIcon []byte

func init() {
	var err error
	appIcon, err = base64.StdEncoding.DecodeString(appIconB64)
	if err != nil {
		log.Printf("no se pudo decodificar el icono embebido: %v", err)
		appIcon = nil
	}
}

const (
	wmSetIcon      = 0x0080 // WM_SETICON
	iconBig        = 1
	iconSmall      = 0
	imageIcon      = 1 // IMAGE_ICON
	lrLoadFromFile = 0x00000010
	lrDefaultSize  = 0x00000040
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	procLoadImageW      = user32.NewProc("LoadImageW")
	procSendMessageW    = user32.NewProc("SendMessageW")
	procSetClassLongPtr = user32.NewProc("SetClassLongPtrW")
)

// setWindowIcon asigna el ícono de la ventana (y de la clase, para barra de
// tareas / Alt+Tab) a partir del ICO embebido en el ejecutable. Es
// mejor-esfuerzo: si no se puede, la aplicación sigue funcionando sin ícono
// personalizado.
func setWindowIcon(hwnd unsafe.Pointer) error {
	if len(appIcon) == 0 {
		return nil
	}

	dir, err := os.MkdirTemp("", "lax-icon-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	icoPath := filepath.Join(dir, "app.ico")
	if err := os.WriteFile(icoPath, appIcon, 0o644); err != nil {
		return err
	}

	utf16, err := windows.UTF16PtrFromString(icoPath)
	if err != nil {
		return err
	}

	hwndPtr := uintptr(hwnd)
	flags := uintptr(lrLoadFromFile | lrDefaultSize)

	r1, _, _ := procLoadImageW.Call(
		0,
		uintptr(unsafe.Pointer(utf16)),
		uintptr(imageIcon),
		0,
		0,
		flags,
	)
	if r1 == 0 {
		return nil
	}
	hicon := r1

	procSendMessageW.Call(hwndPtr, uintptr(wmSetIcon), uintptr(iconBig), hicon)
	procSendMessageW.Call(hwndPtr, uintptr(wmSetIcon), uintptr(iconSmall), hicon)

	gclpHicon := -14   // GCLP_HICON
	gclpHiconSm := -34 // GCLP_HICONSM
	procSetClassLongPtr.Call(hwndPtr, uintptr(gclpHicon), hicon)
	procSetClassLongPtr.Call(hwndPtr, uintptr(gclpHiconSm), hicon)

	return nil
}
