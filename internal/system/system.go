// Package system lee lo que el instalador necesita saber de la máquina
// para una instalación limpia: discos, firmware y zonas horarias.
package system

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// LiveISO informa si cactus corre desde el ISO de Arch (archiso). Solo ahí
// se ofrece la instalación limpia con selección de disco.
func LiveISO() bool {
	_, err := os.Stat("/run/archiso")
	return err == nil
}

// UEFI informa si la máquina arrancó en modo UEFI.
func UEFI() bool {
	_, err := os.Stat("/sys/firmware/efi")
	return err == nil
}

// Disk es un disco donde se puede instalar.
type Disk struct {
	Path       string // /dev/nvme0n1
	Model      string
	SizeBytes  int64
	SectorSize int64 // tamaño de sector lógico en bytes
	Removable  bool
	Transport  string // nvme, sata, usb…
}

// SizeLabel muestra el tamaño en GB, como lo venden los fabricantes.
func (d Disk) SizeLabel() string {
	gb := float64(d.SizeBytes) / 1e9
	if gb >= 1000 {
		return fmt.Sprintf("%.1f TB", gb/1000)
	}
	return fmt.Sprintf("%.0f GB", gb)
}

// MinDiskBytes es el tamaño mínimo de disco que acepta cactus.
const MinDiskBytes = 32 * 1000 * 1000 * 1000

type lsblkOut struct {
	Blockdevices []struct {
		Path   string      `json:"path"`
		Model  *string     `json:"model"`
		Size   json.Number `json:"size"`
		Type   string      `json:"type"`
		Rm     any         `json:"rm"`
		Tran   *string     `json:"tran"`
		LogSec json.Number `json:"log-sec"`
		RO     any         `json:"ro"`
	} `json:"blockdevices"`
}

// Disks lista los discos con lsblk. bootDev es el dispositivo desde el que
// arrancó el ISO (se excluye para no borrar el pendrive de instalación).
func Disks(bootDev string) ([]Disk, error) {
	out, err := exec.Command("lsblk", "--json", "--bytes", "--nodeps", "--output", "PATH,MODEL,SIZE,TYPE,RM,TRAN,LOG-SEC,RO").Output()
	if err != nil {
		return nil, fmt.Errorf("lsblk: %w", err)
	}
	return parseLsblk(out, bootDev)
}

func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x == "1" || x == "true"
	case float64:
		return x != 0
	}
	return false
}

func parseLsblk(data []byte, bootDev string) ([]Disk, error) {
	var o lsblkOut
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, i18n.Errorf("salida de lsblk inesperada: %w", err)
	}
	var disks []Disk
	for _, b := range o.Blockdevices {
		if b.Type != "disk" || truthy(b.RO) || b.Path == bootDev {
			continue
		}
		size, _ := b.Size.Int64()
		if size < MinDiskBytes {
			continue
		}
		sec, _ := b.LogSec.Int64()
		if sec == 0 {
			sec = 512
		}
		d := Disk{Path: b.Path, SizeBytes: size, SectorSize: sec, Removable: truthy(b.Rm)}
		if b.Model != nil {
			d.Model = strings.TrimSpace(*b.Model)
		}
		if b.Tran != nil {
			d.Transport = *b.Tran
		}
		disks = append(disks, d)
	}
	return disks, nil
}

// BootDevice devuelve el disco desde el que arrancó el ISO, si se puede saber.
func BootDevice() string {
	out, err := exec.Command("findmnt", "--noheadings", "--output", "SOURCE", "/run/archiso/bootmnt").Output()
	if err != nil {
		return ""
	}
	part := strings.TrimSpace(string(out))
	if part == "" {
		return ""
	}
	parent, err := exec.Command("lsblk", "--noheadings", "--nodeps", "--output", "PKNAME", part).Output()
	if err != nil || strings.TrimSpace(string(parent)) == "" {
		return part
	}
	return "/dev/" + strings.TrimSpace(string(parent))
}

// Timezones lee las zonas horarias de tzdata. Si no puede, devuelve una
// lista corta.
func Timezones() []string {
	f, err := os.Open("/usr/share/zoneinfo/zone1970.tab")
	if err != nil {
		return fallbackTimezones
	}
	defer f.Close()
	return parseZoneTab(f)
}

func parseZoneTab(f *os.File) []string {
	seen := map[string]bool{"UTC": true}
	zones := []string{"UTC"}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "#") {
			continue
		}
		cols := strings.Split(l, "\t")
		if len(cols) >= 3 && !seen[cols[2]] {
			seen[cols[2]] = true
			zones = append(zones, cols[2])
		}
	}
	sort.Strings(zones[1:])
	return zones
}

var fallbackTimezones = []string{
	"UTC",
	"America/Argentina/Buenos_Aires", "America/Bogota", "America/Caracas", "America/Lima",
	"America/Mexico_City", "America/Montevideo", "America/New_York", "America/Santiago",
	"America/Sao_Paulo", "Europe/Madrid",
}

// KernelModules revisa que el kernel que está corriendo encuentre sus
// módulos (vfat para la partición de arranque, btrfs para el sistema). En
// un ISO, si se actualiza el paquete del kernel en la sesión live, se
// borran los módulos del kernel arrancado y montar /boot falla con
// "unknown filesystem type 'vfat'".
func KernelModules(modulesRoot, release string, modprobe func(name string) error) error {
	dir := modulesRoot + "/" + release
	if _, err := os.Stat(dir); err != nil {
		return i18n.Errorf("el kernel que está corriendo (%s) no tiene sus módulos en %s: se actualizó el kernel en esta sesión. Reiniciá desde el ISO y volvé a correr cactus sin actualizar el sistema live", release, modulesRoot)
	}
	for _, m := range []string{"vfat", "btrfs"} {
		if err := modprobe(m); err != nil {
			return i18n.Errorf("no se pudo cargar el módulo %s del kernel (%v). Reiniciá desde el ISO y volvé a correr cactus", m, err)
		}
	}
	return nil
}
