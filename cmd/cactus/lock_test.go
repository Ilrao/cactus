package main

import (
	"path/filepath"
	"testing"
)

// Mientras uno escucha, otro no puede; al terminar, sí.
func TestTryLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "voz.lock")
	unlock, ok := tryLock(path)
	if !ok {
		t.Fatal("el primero tenía que poder")
	}
	if _, ok := tryLock(path); ok {
		t.Fatal("el segundo no tenía que poder mientras el primero escucha")
	}
	unlock()
	again, ok := tryLock(path)
	if !ok {
		t.Fatal("después de soltarlo, sí")
	}
	again()
}
