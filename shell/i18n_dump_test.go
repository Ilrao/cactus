package shell

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// Con CACTUS_I18N_DUMP=<archivo>, escribe las claves con el archivo donde
// están (para traducir).
func TestI18nDump(t *testing.T) {
	out := os.Getenv("CACTUS_I18N_DUMP")
	if out == "" {
		t.Skip()
	}
	keys := i18nKeys(t)
	type entry struct{ Key, File string }
	var list []entry
	for k, f := range keys {
		list = append(list, entry{k, f})
	}
	slices.SortFunc(list, func(a, b entry) int {
		if a.File != b.File {
			if a.File < b.File {
				return -1
			}
			return 1
		}
		if a.Key < b.Key {
			return -1
		}
		return 1
	})
	b, _ := json.MarshalIndent(list, "", " ")
	os.WriteFile(out, b, 0o644)
}
