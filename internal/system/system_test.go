package system

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLsblk(t *testing.T) {
	data := []byte(`{"blockdevices":[
	 {"path":"/dev/nvme0n1","model":"Samsung SSD 980 ","size":500107862016,"type":"disk","rm":false,"tran":"nvme","log-sec":512,"ro":false},
	 {"path":"/dev/sda","model":"Kingston DataTraveler","size":31037849600,"type":"disk","rm":true,"tran":"usb","log-sec":512,"ro":false},
	 {"path":"/dev/sdb","model":"WD Blue","size":1000204886016,"type":"disk","rm":"0","tran":"sata","log-sec":4096,"ro":"0"},
	 {"path":"/dev/sr0","model":"DVD","size":1073741312,"type":"rom","rm":true,"tran":"sata","log-sec":2048,"ro":false},
	 {"path":"/dev/loop0","model":null,"size":800000000000,"type":"loop","rm":false,"tran":null,"log-sec":512,"ro":true}
	]}`)
	disks, err := parseLsblk(data, "/dev/sdb")
	if err != nil {
		t.Fatal(err)
	}
	// sda es chico, sdb es el de arranque, sr0 y loop0 no son discos.
	if len(disks) != 1 {
		t.Fatalf("got %+v", disks)
	}
	d := disks[0]
	if d.Path != "/dev/nvme0n1" || d.Model != "Samsung SSD 980" || d.SectorSize != 512 || d.SizeLabel() != "500 GB" {
		t.Fatalf("got %+v (%s)", d, d.SizeLabel())
	}
}

func TestParseZoneTab(t *testing.T) {
	p := filepath.Join(t.TempDir(), "zone1970.tab")
	os.WriteFile(p, []byte("# comentario\nAR\t-3436-05825\tAmerica/Argentina/Buenos_Aires\nES\t+4024-00341\tEurope/Madrid\n"), 0o644)
	f, _ := os.Open(p)
	defer f.Close()
	got := parseZoneTab(f)
	if len(got) != 3 || got[0] != "UTC" || got[1] != "America/Argentina/Buenos_Aires" {
		t.Fatalf("got %v", got)
	}
}

func TestLanguagesPointToKnownKeyboards(t *testing.T) {
	for _, l := range Languages {
		if _, ok := KeyboardByID(l.Keyboard); !ok {
			t.Errorf("%s sugiere un teclado que no existe: %s", l.Locale, l.Keyboard)
		}
	}
}

func TestKernelModules(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "7.3.6-1-cachyos"), 0o755)
	ok := func(string) error { return nil }
	if err := KernelModules(root, "7.3.6-1-cachyos", ok); err != nil {
		t.Fatal(err)
	}
	err := KernelModules(root, "7.3.5-1-cachyos", ok)
	if err == nil || !strings.Contains(err.Error(), "Reiniciá") {
		t.Fatalf("sin los módulos del kernel arrancado: %v", err)
	}
	fail := func(m string) error {
		if m == "vfat" {
			return errors.New("not found")
		}
		return nil
	}
	if err := KernelModules(root, "7.3.6-1-cachyos", fail); err == nil || !strings.Contains(err.Error(), "vfat") {
		t.Fatalf("%v", err)
	}
}

func TestUILanguage(t *testing.T) {
	for in, want := range map[string]string{
		"es_AR": "es", "en_US.UTF-8": "en", "pt_BR": "pt", "pt_PT.UTF-8": "pt",
		"ja_JP.UTF-8": "ja", "C.UTF-8": "es", "": "es", "de_DE": "es", "en": "en",
	} {
		if got := UILanguage(in); got != want {
			t.Errorf("UILanguage(%q) = %q, quiero %q", in, got, want)
		}
	}
	for _, l := range Languages {
		if UILanguage(l.Locale) == "es" && !strings.HasPrefix(l.Locale, "es") {
			t.Errorf("%s no tiene traducción de la interfaz", l.Locale)
		}
	}
}
