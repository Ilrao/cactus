package pkgsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// fakeInstall reemplaza el comando por un script que imprime out y sale con code.
func fakeInstall(t *testing.T, source, out string, code int) {
	t.Helper()
	old := installCommand
	t.Cleanup(func() { installCommand = old })
	installCommand = func(ctx context.Context, name string) (*exec.Cmd, string, error) {
		script := "printf '%s' \"$OUT\"; exit " + string(rune('0'+code/100)) + string(rune('0'+code/10%10)) + string(rune('0'+code%10))
		cmd := exec.CommandContext(ctx, "bash", "-c", script)
		cmd.Env = append(cmd.Environ(), "OUT="+out)
		return cmd, source, nil
	}
}

func events(t *testing.T, buf *bytes.Buffer) []Event {
	t.Helper()
	var out []Event
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var e Event
		if err := json.Unmarshal([]byte(l), &e); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		out = append(out, e)
	}
	return out
}

func TestInstallEventsRepo(t *testing.T) {
	fakeInstall(t, "repo", "resolving dependencies...\nPackages (2) a-1 scrcpy-2\n\x1b[1m:: Proceed\x1b[0m\n a downloading...\r scrcpy downloading...\n(1/2) installing a\n(2/2) installing scrcpy\n", 0)
	var buf bytes.Buffer
	if err := InstallEvents(context.Background(), "scrcpy", false, &buf); err != nil {
		t.Fatal(err)
	}
	ev := events(t, &buf)
	if ev[0].Event != "start" || ev[0].Source != "repo" || ev[len(ev)-1].Event != "done" {
		t.Fatalf("eventos: %+v", ev)
	}
	last, logs := 0.0, 0
	for _, e := range ev {
		switch e.Event {
		case "progress":
			if e.Percent < last {
				t.Fatalf("el avance bajó: %v → %v", last, e.Percent)
			}
			last = e.Percent
		case "log":
			logs++
			if strings.Contains(e.Text, "\x1b") {
				t.Fatalf("quedó un código ANSI: %q", e.Text)
			}
		}
	}
	if last != 100 || logs != 7 {
		t.Fatalf("avance %v, %d líneas", last, logs)
	}
}

func TestInstallEventsAURBuildsFirst(t *testing.T) {
	fakeInstall(t, "aur", "==> Making package: foo 1-1\n==> Retrieving sources...\n==> Finished making: foo\nPackages (1) foo-1-1\n(1/1) installing foo\n", 0)
	var buf bytes.Buffer
	if err := InstallEvents(context.Background(), "foo", false, &buf); err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, e := range events(t, &buf) {
		if e.Event == "progress" {
			labels = append(labels, e.Label)
			if e.Label == "Compilando foo" && e.Percent > 60 {
				t.Fatalf("compilar no pasa del 60 %%: %v", e.Percent)
			}
		}
	}
	if labels[0] != "Compilando foo" {
		t.Fatalf("etiquetas: %v", labels)
	}
}

func TestInstallEventsCancelled(t *testing.T) {
	fakeInstall(t, "repo", "", 126)
	var buf bytes.Buffer
	if InstallEvents(context.Background(), "scrcpy", false, &buf) == nil {
		t.Fatal("tenía que fallar")
	}
	ev := events(t, &buf)
	if e := ev[len(ev)-1]; e.Event != "error" || !e.Cancelled {
		t.Fatalf("%+v", e)
	}
}

func TestInstallEventsRefusesX11(t *testing.T) {
	var buf bytes.Buffer
	if InstallEvents(context.Background(), "xterm", false, &buf) == nil {
		t.Fatal("xterm es de X11")
	}
	if ev := events(t, &buf); len(ev) != 1 || ev[0].Event != "error" {
		t.Fatalf("%+v", ev)
	}
}
