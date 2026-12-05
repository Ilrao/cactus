package rgb

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestArgs(t *testing.T) {
	cases := map[Settings]string{
		{Effect: Static, Color: "#9dd59a"}:   "--mode static --color 9DD59A",
		{Effect: Breathing, Color: "FF6F91"}: "--mode breathing --color FF6F91",
		{Effect: Spectrum}:                   "--mode spectrum cycle",
		{Effect: Off, Color: "nada"}:         "--mode static --color 000000",
	}
	for s, want := range cases {
		got, err := Args(s)
		if err != nil || strings.Join(got, " ") != want {
			t.Errorf("%+v: %q %v", s, got, err)
		}
	}
	if _, err := Args(Settings{Effect: Static, Color: "verde"}); err == nil {
		t.Error("un color inválido tiene que fallar")
	}
	if _, err := Args(Settings{Effect: "disco"}); err == nil {
		t.Error("un efecto desconocido tiene que fallar")
	}
}

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cactus", "rgb.toml")
	if Load(path) != Defaults {
		t.Fatal("sin archivo van los valores por defecto")
	}
	want := Settings{Effect: Breathing, Color: "FF6F91", FollowTheme: false}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != want {
		t.Fatalf("%+v", got)
	}
}

func TestDevicesAndApply(t *testing.T) {
	var got [][]string
	run := func(_ context.Context, args ...string) (string, error) {
		got = append(got, args)
		if args[0] == "--list-devices" {
			return "Local OpenRGB server connected, running in client mode\n0: ASUS ROG STRIX B650E-F\n1: Corsair Vengeance RGB DDR5\n", nil
		}
		return "Error: Mode 'breathing' not available for device 'Corsair Vengeance RGB DDR5'\n", errors.New("exit status 1")
	}
	devs, err := Devices(context.Background(), run)
	if err != nil || len(devs) != 2 || devs[1] != "Corsair Vengeance RGB DDR5" {
		t.Fatalf("%v %v", devs, err)
	}
	warn, err := Apply(context.Background(), run, Settings{Effect: Breathing, Color: "A6E36F"})
	if err != nil || len(warn) != 1 {
		t.Fatalf("un dispositivo sin el efecto es un aviso, no un error: %v %v", warn, err)
	}
}
