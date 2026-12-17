//go:build !windows

package main

// runGUI: la ventana sólo existe en Windows; en otros sistemas se usa el asistente de consola.
func runGUI(hideConsole bool) bool { return false }
