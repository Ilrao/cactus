package fresh

import (
	"strconv"
	"strings"
	"testing"
)

const ldHelp = `Subdirectories of glibc-hwcaps directories, in priority order:
  x86-64-v4
  x86-64-v3 (supported, searched)
  x86-64-v2 (supported, searched)`

const ldHelpV4 = `Subdirectories of glibc-hwcaps directories, in priority order:
  x86-64-v4 (supported, searched)
  x86-64-v3 (supported, searched)
  x86-64-v2 (supported, searched)`

func cpuinfo(vendor string, family, model int, flags string) string {
	return "processor\t: 0\nvendor_id\t: " + vendor + "\ncpu family\t: " + itoa(family) + "\nmodel\t\t: " + itoa(model) + "\nflags\t\t: fpu sse2 " + flags + "\n"
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestCachyLevel(t *testing.T) {
	cases := []struct {
		ld, cpu, want string
	}{
		{ldHelp, cpuinfo("GenuineIntel", 6, 154, "avx2"), "v3"},
		{ldHelpV4, cpuinfo("GenuineIntel", 6, 143, "avx2 avx512f"), "v4"},
		{ldHelpV4, cpuinfo("AuthenticAMD", 0x19, 0x61, "avx2 avx512f"), "znver4"}, // Zen 4 (7950X)
		{ldHelpV4, cpuinfo("AuthenticAMD", 0x1a, 0x44, "avx2 avx512f"), "znver4"}, // Zen 5
		{ldHelpV4, cpuinfo("AuthenticAMD", 0x19, 0x21, "avx2 avx512f"), "v4"},     // Zen 3: no es znver4
		{"x86-64-v2 (supported, searched)", cpuinfo("GenuineIntel", 6, 42, ""), ""},
	}
	for _, c := range cases {
		if got := CachyLevel(c.ld, c.cpu); got != c.want {
			t.Errorf("%q / %q: %q, quería %q", c.ld[len(c.ld)-30:], c.cpu, got, c.want)
		}
	}
}

const isoConf = `[options]
Architecture = auto

[cachyos]
Include = /etc/pacman.d/cachyos-mirrorlist

[core]
Include = /etc/pacman.d/mirrorlist

[multilib]
Include = /etc/pacman.d/mirrorlist
`

func TestCachyPacmanConf(t *testing.T) {
	got, err := CachyPacmanConf(isoConf, "v3")
	if err != nil {
		t.Fatal(err)
	}
	want := "[cachyos-v3]\nInclude = /etc/pacman.d/cachyos-v3-mirrorlist\n\n[cachyos-core-v3]\nInclude = /etc/pacman.d/cachyos-v3-mirrorlist\n\n[cachyos-extra-v3]\nInclude = /etc/pacman.d/cachyos-v3-mirrorlist\n\n[cachyos]\n"
	if !strings.Contains(got, want) {
		t.Fatalf("pacman.conf:\n%s", got)
	}
	// Los optimizados van antes que [cachyos] y [core], así tienen prioridad.
	if strings.Index(got, "[cachyos-v3]") > strings.Index(got, "[core]") {
		t.Fatal("orden")
	}
	again, _ := CachyPacmanConf(got, "v3")
	if again != got {
		t.Fatal("aplicarlo dos veces no tiene que duplicar los repositorios")
	}

	z, _ := CachyPacmanConf(isoConf, "znver4")
	if !strings.Contains(z, "[cachyos-core-znver4]\nInclude = /etc/pacman.d/cachyos-v4-mirrorlist") {
		t.Fatalf("znver4:\n%s", z)
	}
	if plain, _ := CachyPacmanConf(isoConf, ""); plain != isoConf {
		t.Fatal("sin nivel queda igual")
	}
	if _, err := CachyPacmanConf("[core]\n", "v3"); err == nil {
		t.Fatal("sin [cachyos] tiene que fallar")
	}
}
