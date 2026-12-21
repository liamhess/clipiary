package themes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Import copies v1's own themes (v1Dir: v1's themes folder; not the built-in
// ones, which v1 wrote there too) into dir, once: it does nothing when dir
// exists. Textures (v1's theme builder) don't come along: v2 doesn't draw them.
func Import(v1Dir, dir string) (n int, err error) {
	if dir == "" {
		return 0, nil
	}
	if _, err := os.Stat(dir); err == nil {
		return 0, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	entries, _ := os.ReadDir(v1Dir)
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(v1Dir, e.Name()))
		if err != nil {
			continue
		}
		h, err := parse(b)
		if err != nil || IsBuiltin(h.ID) {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), b, 0o644); err != nil {
			return n, fmt.Errorf("importing theme %s: %w", e.Name(), err)
		}
		n++
	}
	return n, nil
}
