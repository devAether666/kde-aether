package installer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ParseKCSRC parses an INI-style .kcsrc file and returns (group, key, value) triples.
// Exported so it can be unit-tested without touching the filesystem.
// Lines starting with '#' or ';' are treated as comments. Values may contain '#'
// (e.g. hex colour codes) and are preserved verbatim.
func ParseKCSRC(data []byte) [][3]string {
	var result [][3]string
	var group string
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			group = line[1 : len(line)-1]
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx < 1 || group == "" {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		result = append(result, [3]string{group, key, val})
	}
	return result
}

// parseAndApplyKCSRC reads a .kcsrc file and writes each key to configFile via kwriteconfig6.
func parseAndApplyKCSRC(srcPath, configFile string) error {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	for _, entry := range ParseKCSRC(data) {
		group, key, val := entry[0], entry[1], entry[2]
		if err := runCmd("kwriteconfig6",
			"--file", configFile,
			"--group", group,
			"--key", key, val,
		); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: klassyrc [%s] %s=%s: %v\n", group, key, val, err)
		}
	}
	return nil
}

// ActivateKlassy sets Klassy as the active window decoration and applies the preset to klassyrc.
func ActivateKlassy(distDir, name string) error {
	home, _ := os.UserHomeDir()
	src := filepath.Join(distDir, "klassy", name+".kcsrc")
	dst := filepath.Join(home, ".config", "klassy-"+strings.ToLower(name)+".kcsrc")

	if err := copyFile(src, dst); err != nil {
		return fmt.Errorf("copy kcsrc: %w", err)
	}

	if err := parseAndApplyKCSRC(dst, "klassyrc"); err != nil {
		return fmt.Errorf("apply klassyrc: %w", err)
	}

	// Activate Klassy as the window decoration plugin
	if err := runCmd("kwriteconfig6",
		"--file", "kwinrc",
		"--group", "org.kde.kdecoration2",
		"--key", "library", "org.kde.klassy",
	); err != nil {
		return fmt.Errorf("set kdecoration2 library: %w", err)
	}
	if err := runCmd("kwriteconfig6",
		"--file", "kwinrc",
		"--group", "org.kde.kdecoration2",
		"--key", "theme", "",
	); err != nil {
		return fmt.Errorf("set kdecoration2 theme: %w", err)
	}

	fmt.Printf("  klassy activated → %s\n", dst)
	fmt.Println("  → Window decoration: Klassy with Aether preset applied")
	return nil
}
