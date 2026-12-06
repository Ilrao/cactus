package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/progress"
	"github.com/oarpy/cactus/internal/tui"
)

// lineWriter corta la salida de los comandos en líneas (pacman usa \r
// para su barra), las manda a la pantalla de progreso y las guarda tal cual
// en el registro.
type lineWriter struct {
	mu       sync.Mutex
	log      io.Writer
	lines    chan<- string
	buf      bytes.Buffer
	onMarker func() // se llama una vez con el primer aviso de cactus
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.log.Write(p)
	w.buf.Write(p)
	for {
		b := w.buf.Bytes()
		i := bytes.IndexAny(b, "\r\n")
		if i < 0 {
			break
		}
		line := string(b[:i])
		w.buf.Next(i + 1)
		if strings.HasPrefix(line, progress.Marker) && w.onMarker != nil {
			f := w.onMarker
			w.onMarker = nil
			f()
		}
		w.lines <- line
	}
	return len(p), nil
}

// whenMarker hace que f se llame con el próximo aviso de cactus.
func (w *lineWriter) whenMarker(f func()) {
	w.mu.Lock()
	w.onMarker = f
	w.mu.Unlock()
}

// installLogPath es ~/.local/state/cactus/install.log.
func installLogPath() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "cactus", "install.log")
}

// runWithProgress corre work mostrando el cactus que se colorea con el
// porcentaje; lo que imprimen los comandos queda en el registro (y a la
// vista con la tecla d). release suelta la terminal hasta el próximo aviso
// de cactus: sirve para que se vea el pedido de contraseña de pkexec. Sin
// terminal (o con verbose), muestra la salida tal cual.
func runWithProgress(style, title string, tr *progress.Tracker, verbose bool, work func(out io.Writer, release func()) error) error {
	logPath := installLogPath()
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return err
	}
	logFile, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer logFile.Close()

	if verbose || !term.IsTerminal(os.Stdout.Fd()) {
		out := io.MultiWriter(os.Stdout, logFile)
		return work(out, func() {})
	}

	lines := make(chan string, 8192)
	done := make(chan error, 1)
	started := make(chan struct{})
	w := &lineWriter{log: logFile, lines: lines}
	model := tui.NewProgress(style, title, logPath, tr, lines, done).OnStart(started)
	prog := tea.NewProgram(model, tea.WithAltScreen())

	var released sync.Mutex // tomado mientras la terminal está suelta
	isReleased := false
	restore := func() {
		released.Lock()
		defer released.Unlock()
		if isReleased {
			isReleased = false
			prog.RestoreTerminal()
		}
	}
	release := func() {
		released.Lock()
		if err := prog.ReleaseTerminal(); err != nil {
			released.Unlock()
			return
		}
		isReleased = true
		released.Unlock()
		fmt.Println("\n" + i18n.T("Para instalar hace falta tu contraseña (la pide polkit: en una ventana o acá abajo)."))
		w.whenMarker(restore)
	}

	go func() {
		<-started
		err := work(w, release)
		// Si falló antes de autenticarse (contraseña cancelada), la pantalla
		// vuelve para mostrar el error.
		w.whenMarker(nil)
		restore()
		done <- err
	}()

	final, err := prog.Run()
	if err != nil {
		return err
	}
	if err := final.(tui.Progress).Err(); err != nil {
		return i18n.Errorf("%w (registro completo: %s)", err, logPath)
	}
	return nil
}
