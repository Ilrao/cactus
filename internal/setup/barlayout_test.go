package setup

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Ilrao/cactus/shell"
)

// Prueba las ediciones del diseño de la barra (shell/cactus/bar/layout.js)
// con el motor de QML de Qt, si está instalado.
func TestBarLayout(t *testing.T) {
	bin, err := exec.LookPath("qml6")
	if err != nil {
		bin = "/usr/lib/qt6/bin/qml"
		if _, err := os.Stat(bin); err != nil {
			t.Skip("el runtime de QML de Qt 6 no está instalado")
		}
	}
	js, err := shell.Files.ReadFile("cactus/bar/layout.js")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "layout.js"), js, 0o644)
	os.WriteFile(filepath.Join(dir, "test.qml"), []byte(`import QtQuick
import "layout.js" as L
QtObject {
    Component.onCompleted: {
        const base = { left: [["workspaces"]], center: [["clock"]], right: [["network", "volume", "battery"], ["tuna"]] };
        const before = JSON.stringify(base);
        const out = {
            swap: L.move(base, "volume", -1).right,
            leave: L.move(base, "network", -1).right,
            jump: L.move(L.move(base, "network", -1), "network", -1),
            edgeRight: L.move(base, "tuna", 1).right,
            canTuna: L.can(base, "tuna"),
            canWorkspaces: L.can(base, "workspaces"),
            join: L.joinPrevious(base, "tuna").right,
            split: L.split(base, "volume").right,
            add: L.add(base, "media", "left").left,
            remove: L.remove(base, "clock").center,
            normalize: L.normalize({ left: ["workspaces", ["x", "clock", "clock"]], right: [[]] }, ["workspaces", "clock"]),
            intoGroup: L.place(base, "tuna", "right", 0, 1).right,
            withinGroup: L.place(base, "network", "right", 0, 3).right,
            newPill: L.place(base, "volume", "left", -1, 0),
            fromOutside: L.place(base, "media", "center", 0, 0).center,
            lastOfGroup: L.place(base, "clock", "right", 1, 0),
            zoneLeft: L.moveZone(base, "volume", -1),
            zoneEdge: L.moveZone(base, "workspaces", -1).left,
            stepBefore: L.step(base, "volume", -1).right,
            stepOut: L.step(base, "battery", 1).right,
            stepPill: L.step(base, "tuna", -1).right,
            untouched: JSON.stringify(base) === before
        };
        console.log("RESULT " + JSON.stringify(out));
        Qt.quit();
    }
}
`), 0o644)
	cmd := exec.Command(bin, filepath.Join(dir, "test.qml"))
	cmd.Env = append(os.Environ(), "QT_QPA_PLATFORM=offscreen", "XDG_RUNTIME_DIR="+dir)
	out, _ := cmd.CombinedOutput()
	i := strings.Index(string(out), "RESULT ")
	if i < 0 {
		t.Fatalf("no hubo resultado:\n%s", out)
	}
	line := strings.SplitN(string(out[i+len("RESULT "):]), "\n", 2)[0]
	var got map[string]any
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("%v: %s", err, line)
	}
	want := map[string]string{
		// Dentro de la píldora, intercambia con el vecino.
		"swap": `[["volume","network","battery"],["tuna"]]`,
		// En el borde de la píldora, sale a una propia.
		"leave": `[["network"],["volume","battery"],["tuna"]]`,
		// Solo y en el borde de la zona, pasa a la zona de al lado.
		"jump": `{"center":[["clock"],["network"]],"left":[["workspaces"]],"right":[["volume","battery"],["tuna"]]}`,
		// En el extremo derecho de la barra no se mueve.
		"edgeRight":     `[["network","volume","battery"],["tuna"]]`,
		"canTuna":       `{"after":false,"before":true,"join":true,"left":true,"right":false,"split":false,"zoneLeft":true,"zoneRight":false}`,
		"canWorkspaces": `{"after":false,"before":false,"join":false,"left":false,"right":true,"split":false,"zoneLeft":false,"zoneRight":true}`,
		// A la zona de al lado, en una píldora propia al final.
		"zoneLeft": `{"center":[["clock"],["volume"]],"left":[["workspaces"]],"right":[["network","battery"],["tuna"]]}`,
		"zoneEdge": `[["workspaces"]]`,
		// Antes y después: dentro de la píldora, sale de ella o salta la vecina.
		"stepBefore": `[["volume","network","battery"],["tuna"]]`,
		"stepOut":    `[["network","volume"],["battery"],["tuna"]]`,
		"stepPill":   `[["tuna"],["network","volume","battery"]]`,
		"join":          `[["network","volume","battery","tuna"]]`,
		"split":         `[["network","battery"],["volume"],["tuna"]]`,
		"add":           `[["workspaces"],["media"]]`,
		"remove":        `[]`,
		// Saca lo desconocido, lo repetido y los grupos vacíos.
		"normalize": `{"center":[],"left":[["workspaces"],["clock"]],"right":[]}`,
		// Arrastrar a una píldora: entra en esa posición.
		"intoGroup": `[["network","tuna","volume","battery"]]`,
		// Dentro de la misma píldora, al final.
		"withinGroup": `[["volume","battery","network"],["tuna"]]`,
		// Como píldora nueva al principio de otra zona.
		"newPill": `{"center":[["clock"]],"left":[["volume"],["workspaces"]],"right":[["network","battery"],["tuna"]]}`,
		// Uno que no estaba en la barra.
		"fromOutside": `[["media","clock"]]`,
		// Si se va el último de una píldora, la píldora vacía desaparece.
		"lastOfGroup": `{"center":[],"left":[["workspaces"]],"right":[["network","volume","battery"],["clock","tuna"]]}`,
		// Ninguna función cambia el diseño que recibe.
		"untouched": `true`,
	}
	for k, w := range want {
		b, _ := json.Marshal(got[k])
		if string(b) != w {
			t.Errorf("%s = %s, quería %s", k, b, w)
		}
	}
}
