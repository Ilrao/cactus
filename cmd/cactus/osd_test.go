package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBrightnessPercent(t *testing.T) {
	if p, ok := brightnessPercent("intel_backlight,backlight,1234,62%,2000\n"); !ok || p != "62" {
		t.Fatalf("%q %v", p, ok)
	}
	if _, ok := brightnessPercent("nada"); ok {
		t.Fatal("tenía que fallar")
	}
}

func TestWatchCapsLock(t *testing.T) {
	dir := t.TempDir()
	led := filepath.Join(dir, "brightness")
	os.WriteFile(led, []byte("0\n"), 0o644)
	r, w, _ := os.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		watchCapsLock(ctx, w, func() []string { return []string{led} }, 10*time.Millisecond)
		w.Close()
		close(done)
	}()
	time.Sleep(40 * time.Millisecond)
	os.WriteFile(led, []byte("1\n"), 0o644)
	time.Sleep(40 * time.Millisecond)
	os.WriteFile(led, []byte("0\n"), 0o644)
	time.Sleep(40 * time.Millisecond)
	cancel()
	<-done
	b := make([]byte, 64)
	n, _ := r.Read(b)
	if got := strings.Fields(string(b[:n])); strings.Join(got, ",") != "off,on,off" {
		t.Fatalf("%v", got)
	}
}
