package main

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Cada mensaje de install.sh que se usa existe en los cuatro idiomas y sale
// bien: un mensaje que se llamaba a sí mismo (es:keyring → msg keyring)
// hacía caer bash con "Segmentation fault" en el ISO, donde no hay LANG y
// el idioma es español.
func TestInstallScriptMessages(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("falta bash")
	}
	b, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	start := strings.Index(src, "\nmsg() {\n")
	if start < 0 {
		t.Fatal("no encontré msg() en install.sh")
	}
	end := strings.Index(src[start:], "\n}\n")
	fn := src[start : start+end+3]
	body := fn[len("\nmsg() {\n"):]
	if regexp.MustCompile(`\bmsg\s`).MatchString(body) {
		t.Fatal("msg se llama a sí misma: bash se cae con Segmentation fault")
	}
	rest := src[:start] + src[start+end+3:]
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`\bmsg ([a-z][a-z-]*)`).FindAllStringSubmatch(rest, -1) {
		keys[m[1]] = true
	}
	if len(keys) == 0 {
		t.Fatal("no encontré usos de msg")
	}
	for _, lang := range []string{"es", "en", "pt", "ja"} {
		for key := range keys {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			out, err := exec.CommandContext(ctx, bash, "-c", "lang="+lang+"\n"+fn+"\nmsg "+key+" dato").CombinedOutput()
			cancel()
			if err != nil {
				t.Errorf("%s:%s falló: %v\n%s", lang, key, err, out)
				continue
			}
			if strings.TrimSpace(string(out)) == "" {
				t.Errorf("%s:%s no tiene texto", lang, key)
			}
		}
	}
}
