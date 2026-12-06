package tuna

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// UndoEntry es un cambio de Tuna como root que se puede deshacer: el
// número del snapshot "pre" que sacó snapshot.Wrap antes de ejecutarlo.
type UndoEntry struct {
	Pre     int       `json:"pre"`
	Command string    `json:"command"`
	Turn    string    `json:"turn"`
	At      time.Time `json:"at"`
}

// Los cambios de cada pedido se agrupan por turno: el proceso que atiende
// el pedido (voz, launcher, terminal) escribe el turno en tuna-turn, y la
// herramienta run_command (que con Claude Code corre en otro proceso, el
// servidor MCP) lo lee al guardar cada cambio.
func stateDir(home string) string { return filepath.Join(home, ".local", "state", "cactus") }
func undoPath(home string) string { return filepath.Join(stateDir(home), "tuna-undo.json") }
func turnPath(home string) string { return filepath.Join(stateDir(home), "tuna-turn") }
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// BeginTurn empieza un pedido nuevo y devuelve su identificador.
func BeginTurn(home string) string {
	id := strconv.FormatInt(time.Now().UnixNano(), 10)
	_ = writeFile(turnPath(home), []byte(id))
	return id
}

func currentTurn(home string) string {
	b, err := os.ReadFile(turnPath(home))
	if err != nil {
		return ""
	}
	return string(b)
}

func loadUndo(home string) []UndoEntry {
	var list []UndoEntry
	if b, err := os.ReadFile(undoPath(home)); err == nil {
		_ = json.Unmarshal(b, &list)
	}
	return list
}

func saveUndo(home string, list []UndoEntry) error {
	if len(list) > 30 {
		list = list[len(list)-30:]
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(undoPath(home), b)
}

// RecordUndo guarda un cambio del pedido en curso.
func RecordUndo(home string, pre int, command string) error {
	list := append(loadUndo(home), UndoEntry{Pre: pre, Command: command, Turn: currentTurn(home), At: time.Now()})
	return saveUndo(home, list)
}

// TurnUndo devuelve los cambios de un pedido, del más viejo al más nuevo.
func TurnUndo(home, turn string) []UndoEntry {
	var out []UndoEntry
	for _, e := range loadUndo(home) {
		if e.Turn == turn {
			out = append(out, e)
		}
	}
	return out
}

// LastUndo devuelve los cambios del último pedido que hizo alguno.
func LastUndo(home string) []UndoEntry {
	list := loadUndo(home)
	if len(list) == 0 {
		return nil
	}
	return TurnUndo(home, list[len(list)-1].Turn)
}

// DropUndo olvida los cambios de un pedido (ya deshechos).
func DropUndo(home, turn string) error {
	var keep []UndoEntry
	for _, e := range loadUndo(home) {
		if e.Turn != turn {
			keep = append(keep, e)
		}
	}
	return saveUndo(home, keep)
}
