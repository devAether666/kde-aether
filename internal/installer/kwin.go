package installer

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ApplyKWinPatch reads a kwinrc-patch file and applies all settings via kwriteconfig6.
func ApplyKWinPatch(patchPath string) error {
	data, err := os.ReadFile(patchPath)
	if err != nil {
		return fmt.Errorf("read kwinrc-patch: %w", err)
	}

	var group, subgroup string
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inner := line[1 : len(line)-1]
			parts := strings.SplitN(inner, "][", 2)
			group = parts[0]
			subgroup = ""
			if len(parts) == 2 {
				subgroup = parts[1]
			}
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx < 1 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if err := kwriteconfig(group, subgroup, key, val); err != nil {
			fmt.Fprintf(os.Stderr, "  warning: kwriteconfig6 [%s] %s=%s: %v\n", group, key, val, err)
		}
	}
	return nil
}

func kwriteconfig(group, subgroup, key, value string) error {
	args := []string{"--file", "kwinrc"}
	if subgroup != "" {
		args = append(args, "--group", group, "--group", subgroup)
	} else {
		args = append(args, "--group", group)
	}
	args = append(args, "--key", key, value)
	return runCmd("kwriteconfig6", args...)
}
