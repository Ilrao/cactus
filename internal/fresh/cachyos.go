package fresh

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Instalación limpia desde el ISO de CachyOS: cactus deja un CachyOS
// completo, como su instalador oficial (cachyos-calamares y
// New-Cli-Installer): los repositorios optimizados para el procesador, sus
// llaves y listas de servidores, sus paquetes base y el kernel linux-cachyos.

// CachyLevel es el nivel de repositorios optimizados que soporta el
// procesador: "znver4", "v4", "v3" o "" (ninguno), con la misma lógica que
// el detect-architecture de CachyOS. ldHelp es la salida de
// /lib/ld-linux-x86-64.so.2 --help y cpuinfo, /proc/cpuinfo.
func CachyLevel(ldHelp, cpuinfo string) string {
	supported := func(level string) bool {
		return regexp.MustCompile(`x86-64-` + level + ` \(supported`).MatchString(ldHelp)
	}
	switch {
	case supported("v4") && isZen45(cpuinfo):
		return "znver4"
	case supported("v4"):
		return "v4"
	case supported("v3"):
		return "v3"
	}
	return ""
}

// isZen45: AMD Zen 4 o Zen 5 con AVX-512 (familia 0x19, modelos 0x10–0x1f o
// 0x60–0xaf, o cualquier modelo de la familia 0x1a).
func isZen45(cpuinfo string) bool {
	field := func(name string) string {
		m := regexp.MustCompile(`(?m)^` + name + `\s*:\s*(.*)$`).FindStringSubmatch(cpuinfo)
		if m == nil {
			return ""
		}
		return strings.TrimSpace(m[1])
	}
	if field("vendor_id") != "AuthenticAMD" || !strings.Contains(" "+field("flags")+" ", " avx512f ") {
		return false
	}
	family, _ := strconv.Atoi(field("cpu family"))
	model, _ := strconv.Atoi(field("model"))
	switch family {
	case 0x1a:
		return true
	case 0x19:
		return (model >= 0x10 && model <= 0x1f) || (model >= 0x60 && model <= 0xaf)
	}
	return false
}

// cachyRepoBlock son los repositorios que van antes de [cachyos].
func cachyRepoBlock(level string) string {
	var names []string
	mirrorlist := "cachyos-v4-mirrorlist"
	switch level {
	case "znver4":
		names = []string{"cachyos-znver4", "cachyos-core-znver4", "cachyos-extra-znver4"}
	case "v4":
		names = []string{"cachyos-v4", "cachyos-core-v4", "cachyos-extra-v4"}
	case "v3":
		names = []string{"cachyos-v3", "cachyos-core-v3", "cachyos-extra-v3"}
		mirrorlist = "cachyos-v3-mirrorlist"
	default:
		return ""
	}
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "[%s]\nInclude = /etc/pacman.d/%s\n\n", n, mirrorlist)
	}
	return b.String()
}

// CachyPacmanConf arma el pacman.conf del sistema nuevo: el de base (el
// pacman-more.conf del ISO, sin "TrustAll" en [cachyos]) con los
// repositorios optimizados agregados antes de [cachyos].
func CachyPacmanConf(base, level string) (string, error) {
	if !regexp.MustCompile(`(?m)^\[cachyos\]\s*$`).MatchString(base) {
		return "", i18n.New("el pacman.conf del ISO no tiene el repositorio [cachyos]")
	}
	block := cachyRepoBlock(level)
	first := strings.SplitN(block, "\n", 2)[0] // por ejemplo "[cachyos-v3]"
	if block == "" || regexp.MustCompile(`(?m)^`+regexp.QuoteMeta(first)+`\s*$`).MatchString(base) {
		return base, nil // nada que agregar, o ya estaban
	}
	return regexp.MustCompile(`(?m)^\[cachyos\]\s*$`).ReplaceAllLiteralString(base, block+"[cachyos]"), nil
}

// CachyPackages son los paquetes de CachyOS que suma la instalación limpia
// (los de base de su instalador, menos chwd: sus perfiles de AMD y el de
// respaldo instalan drivers de X11, y cactus pone los suyos).
var CachyPackages = []string{
	"cachyos-keyring",
	"cachyos-mirrorlist",
	"cachyos-v3-mirrorlist",
	"cachyos-v4-mirrorlist",
	"cachyos-hooks",
	"cachyos-rate-mirrors",
	"cachyos-settings",
	"linux-cachyos-headers",
}

// CachyKernel es el kernel de CachyOS.
const CachyKernel = "linux-cachyos"

// CachyPostInstall carga las llaves de Arch y de CachyOS en el sistema
// nuevo, para que pacman pueda verificar las firmas de los dos.
const CachyPostInstall = "pacman-key --init\npacman-key --populate archlinux cachyos"

// PrepareCachyOS deja el pacman.conf del ISO como el que va a tener el
// sistema nuevo (archinstall lo usa para instalar y lo copia). Devuelve el
// nivel de repositorios elegido.
func PrepareCachyOS() (string, error) {
	ld, _ := exec.Command("/lib/ld-linux-x86-64.so.2", "--help").Output()
	cpu, _ := os.ReadFile("/proc/cpuinfo")
	level := CachyLevel(string(ld), string(cpu))
	// En VirtualBox los repositorios optimizados dan problemas: CachyOS no
	// los usa ahí.
	if out, _ := exec.Command("systemd-detect-virt").Output(); strings.TrimSpace(string(out)) == "oracle" {
		level = ""
	}
	basePath := "/etc/pacman-more.conf"
	base, err := os.ReadFile(basePath)
	if err != nil {
		basePath = "/etc/pacman.conf"
		if base, err = os.ReadFile(basePath); err != nil {
			return "", err
		}
	}
	conf, err := CachyPacmanConf(string(base), level)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile("/etc/pacman.conf", []byte(conf), 0o644); err != nil {
		return "", err
	}
	return level, nil
}
