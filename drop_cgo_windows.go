//go:build windows

package main

// Приём файлов из Проводника: Go только регистрирует приёмник и получает
// уведомления, вся COM-часть живёт в drop_target_windows.c.

/*
#cgo LDFLAGS: -lole32 -lshell32 -luser32
#include <windows.h>
int saturnRegisterDropTarget(uintptr_t hwnd);
*/
import "C"

import (
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
)

const glfwClassName = "GLFW30"

var (
	user32 = syscall.NewLazyDLL("user32.dll")

	procEnumWindows        = user32.NewProc("EnumWindows")
	procGetWindowThreadPID = user32.NewProc("GetWindowThreadProcessId")
	procGetClassName       = user32.NewProc("GetClassNameW")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")
)

var (
	dropUI   *mainUI
	dropOnce sync.Once
)

// dropRegisterDelay выжидает первый кадр окна: если инициализировать OLE во
// время первого рендера, окно остаётся пустым.
const dropRegisterDelay = 3 * time.Second

// dropDebug печатает отладку приёмника файлов при SATURN_DROP_DEBUG=1.
func dropDebug(format string, args ...any) {
	if os.Getenv("SATURN_DROP_DEBUG") == "" {
		return
	}
	if dropUI != nil {
		dropUI.logf("перетаскивание: "+format, args...)
	}
}

// enableNativeDrop подключает приёмник файлов OLE к окну программы.
func enableNativeDrop(m *mainUI) {
	dropUI = m
	go func() {
		time.Sleep(dropRegisterDelay)
		hwnd := waitForWindow()
		if hwnd == 0 {
			dropDebug("окно GLFW не найдено")
			return
		}
		fyne.DoAndWait(func() {
			result := C.saturnRegisterDropTarget(C.uintptr_t(hwnd))
			if result != 0 {
				dropDebug("RegisterDragDrop 0x%X", uint32(result))
				return
			}
			m.logf("Перетаскивание файлов: системный приёмник подключён")
		})
	}()
}

// waitForWindow ищет окно GLFW нашего процесса.
func waitForWindow() uintptr {
	for attempt := 0; attempt < 100; attempt++ {
		if hwnd := findGLFWHwnd(); hwnd != 0 {
			return hwnd
		}
		time.Sleep(100 * time.Millisecond)
	}
	return 0
}

func findGLFWHwnd() uintptr {
	var found uintptr
	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var pid uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if int(pid) != os.Getpid() {
			return 1
		}
		if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
			return 1
		}
		var class [64]uint16
		if n, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), 64); n == 0 {
			return 1
		}
		if syscall.UTF16ToString(class[:]) != glfwClassName {
			return 1
		}
		found = hwnd
		return 0
	})
	procEnumWindows.Call(callback, 0)
	return found
}

// ---------------------------------------------------------------- из C

// saturnDropEnter — курсор с файлами вошёл в окно.
//
//export saturnDropEnter
func saturnDropEnter() {
	if dropUI == nil {
		return
	}
	fyne.Do(func() { dropUI.setDropActive(true) })
}

// saturnDropLeave — курсор ушёл или файлы отпущены.
//
//export saturnDropLeave
func saturnDropLeave() {
	if dropUI == nil {
		return
	}
	fyne.Do(func() { dropUI.setDropActive(false) })
}

// saturnDropFile — путь одного перетащенного файла (UTF-8 от C).
//
//export saturnDropFile
func saturnDropFile(path *C.char) {
	if dropUI == nil || path == nil {
		return
	}
	dropped := C.GoString(path)
	fyne.Do(func() { dropUI.acceptDroppedPaths([]string{dropped}) })
}
