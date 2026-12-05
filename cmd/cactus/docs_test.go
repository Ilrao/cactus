package main

import (
	"os"
	"testing"
)

// El sitio publica el instalador en https://oarrrr.github.io/cactus/install.sh:
// docs/install.sh tiene que ser igual a install.sh (make docs lo copia).
func TestDocsInstallScript(t *testing.T) {
	src, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := os.ReadFile("../../docs/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != string(pub) {
		t.Fatal("docs/install.sh no es igual a install.sh: corré make docs (o cp install.sh docs/install.sh)")
	}
}
