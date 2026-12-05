package desktop

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// Wallpapers maneja el fondo de pantalla. Las imágenes se buscan en Dir y
// la elegida se guarda en State para restaurarla al iniciar Niri.
type Wallpapers struct {
	Dir   string // ~/Pictures/Wallpapers
	State string // ~/.config/cactus/wallpaper
}

var imageExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

// List devuelve las imágenes de Dir, ordenadas por nombre.
func (w Wallpapers) List() ([]string, error) {
	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && imageExt[strings.ToLower(filepath.Ext(e.Name()))] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// Pick muestra las imágenes con fuzzel y aplica la elegida.
func (w Wallpapers) Pick(ctx context.Context) error {
	names, err := w.List()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		_, err := dmenu(ctx, "Fondos: ", []string{"No hay imágenes en " + w.Dir})
		return err
	}
	choice, err := dmenu(ctx, "Fondo: ", names)
	if err != nil || choice == "" {
		return err
	}
	return w.Set(filepath.Join(w.Dir, choice))
}

// Set guarda y aplica un fondo.
func (w Wallpapers) Set(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("no se encontró la imagen: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(w.State), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(w.State, []byte(path+"\n"), 0o644); err != nil {
		return err
	}
	return show(path)
}

// Restore vuelve a poner el último fondo elegido. Sin fondo guardado no
// hace nada.
func (w Wallpapers) Restore() error {
	b, err := os.ReadFile(w.State)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	path := strings.TrimSpace(string(b))
	if path == "" {
		return nil
	}
	return show(path)
}

// show reemplaza el swaybg que esté corriendo por uno nuevo, independiente
// de cactus para que siga vivo cuando cactus termina.
func show(path string) error {
	_ = exec.Command("pkill", "-x", "swaybg").Run()
	cmd := exec.Command("swaybg", "--image", path, "--mode", "fill")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("no se pudo iniciar swaybg: %w", err)
	}
	return cmd.Process.Release()
}
