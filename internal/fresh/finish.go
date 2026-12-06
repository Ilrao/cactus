package fresh

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Después de archinstall, el sistema nuevo sigue montado en Mountpoint.
// Finish copia ahí el binario de cactus (y el código, para actualizarlo
// después) y corre cactus finish adentro con arch-chroot: así, al reiniciar,
// ya está todo instalado y configurado. Si algo falla, saca el binario
// copiado: en el primer inicio cactus-continue lo hace como siempre.

// Mountpoint es donde archinstall deja el sistema nuevo.
const Mountpoint = "/mnt"

// Chroot es el comando para entrar al sistema nuevo (variable para las
// pruebas).
var Chroot = "arch-chroot"

// FinishOptions dice qué copiar y a quién.
type FinishOptions struct {
	Root     string // el sistema nuevo (Mountpoint)
	User     string
	Binary   string // el cactus que corre ahora ("" = este)
	Checkout string // el código de cactus en el ISO ("" = no se copia)
}

// Finish deja todo listo dentro del sistema nuevo.
func Finish(ctx context.Context, o FinishOptions, out io.Writer) error {
	if o.Root == "" {
		o.Root = Mountpoint
	}
	if o.Binary == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		o.Binary = exe
	}
	uid, gid, home, err := lookupUser(filepath.Join(o.Root, "etc", "passwd"), o.User)
	if err != nil {
		return err
	}
	hostHome := filepath.Join(o.Root, home)
	if _, err := os.Stat(hostHome); err != nil {
		return i18n.Errorf("no está el home de %s en el sistema nuevo: %w", o.User, err)
	}
	bin := filepath.Join(hostHome, ".local", "bin", "cactus")
	if err := copyFile(o.Binary, bin, 0o755); err != nil {
		return i18n.Errorf("no se pudo copiar cactus: %w", err)
	}
	if o.Checkout != "" {
		if _, err := os.Stat(filepath.Join(o.Checkout, ".git")); err == nil {
			dst := filepath.Join(hostHome, ".local", "share", "cactus")
			os.RemoveAll(dst)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if b, err := exec.CommandContext(ctx, "cp", "-a", o.Checkout, dst).CombinedOutput(); err != nil {
				fmt.Fprint(out, i18n.Tf("No se copió el código de cactus: %v %s\n", err, b))
			}
		}
	}
	// Todo lo que se creó en el home, del usuario.
	for _, p := range []string{".local"} {
		if err := chownTree(filepath.Join(hostHome, p), uid, gid); err != nil {
			return err
		}
	}

	cmd := exec.CommandContext(ctx, Chroot, o.Root, filepath.Join(home, ".local", "bin", "cactus"), "finish", "--user", o.User)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		// Sin el binario, el primer inicio abre cactus-continue.
		os.Remove(bin)
		return i18n.Errorf("no se pudo terminar adentro del sistema nuevo (%w): lo termina cactus-continue en el primer inicio", err)
	}
	return nil
}

// lookupUser busca uid, gid y home en el /etc/passwd del sistema nuevo.
func lookupUser(passwd, name string) (uid, gid int, home string, err error) {
	f, err := os.Open(passwd)
	if err != nil {
		return 0, 0, "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), ":")
		if len(fields) < 7 || fields[0] != name {
			continue
		}
		uid, _ = strconv.Atoi(fields[2])
		gid, _ = strconv.Atoi(fields[3])
		return uid, gid, fields[5], nil
	}
	return 0, 0, "", i18n.Errorf("no existe el usuario %q en el sistema nuevo", name)
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func chownTree(root string, uid, gid int) error {
	return filepath.Walk(root, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Lchown(p, uid, gid)
	})
}
