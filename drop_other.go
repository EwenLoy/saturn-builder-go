//go:build !windows

package main

// enableNativeDrop на других системах не нужен: перетаскивание принимает
// стандартный обработчик Fyne (window.SetOnDropped).
func enableNativeDrop(*mainUI) {}
