package main

import (
	"os"
	"path/filepath"
	"syscall"
)

// tryLock toma un candado de archivo sin esperar. Devuelve la función que lo
// suelta y false si ya lo tiene otro proceso. El sistema lo suelta solo si
// el proceso termina de golpe.
func tryLock(path string) (func(), bool) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		// Sin dónde poner el candado, mejor seguir que no responder.
		return func() {}, true
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, false
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, true
}

// voiceLockPath es el candado de `cactus tuna voice`: uno por sesión.
func voiceLockPath() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "cactus-tuna-voice.lock")
}
