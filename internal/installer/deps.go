package installer

import (
	"fmt"
	"os"
	"os/exec"
)

// MissingPackages returns required packages not present in installed.
func MissingPackages(installed map[string]bool, required []string) []string {
	var out []string
	for _, p := range required {
		if !installed[p] {
			out = append(out, p)
		}
	}
	return out
}

// PackageInstalled reports whether pacman knows pkg as installed.
func PackageInstalled(pkg string) bool {
	return exec.Command("pacman", "-Q", pkg).Run() == nil
}

func aurHelper() string {
	for _, h := range []string{"paru", "yay"} {
		if _, err := exec.LookPath(h); err == nil {
			return h
		}
	}
	return ""
}

// InstallPackages installs pkgs via the detected AUR helper (or pacman fallback).
func InstallPackages(pkgs []string, dryRun bool) error {
	if len(pkgs) == 0 {
		return nil
	}
	helper := aurHelper()
	var name string
	var args []string
	if helper != "" {
		name, args = helper, append([]string{"-S", "--needed"}, pkgs...)
	} else {
		name, args = "sudo", append([]string{"pacman", "-S", "--needed"}, pkgs...)
	}
	fmt.Printf("  installing: %s %v\n", name, args)
	if dryRun {
		return nil
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// EnsurePackages installs any missing required packages unless noDeps.
func EnsurePackages(required []string, noDeps, dryRun bool) error {
	installed := map[string]bool{}
	for _, p := range required {
		installed[p] = PackageInstalled(p)
	}
	missing := MissingPackages(installed, required)
	if len(missing) == 0 {
		fmt.Println("  all dependencies present")
		return nil
	}
	if noDeps {
		fmt.Printf("  --no-deps: missing %v (install manually)\n", missing)
		return nil
	}
	return InstallPackages(missing, dryRun)
}
