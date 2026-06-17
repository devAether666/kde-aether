package installer_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"aether.dev/kde/internal/installer"
)

func testdataDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "plugins")
}

func TestLoadPlugins(t *testing.T) {
	plugins, err := installer.LoadPlugins(testdataDir())
	if err != nil {
		t.Fatalf("LoadPlugins error: %v", err)
	}
	if len(plugins) != 2 {
		t.Fatalf("LoadPlugins returned %d plugins, want 2", len(plugins))
	}
	names := map[string]bool{}
	for _, p := range plugins {
		names[p.Name] = true
	}
	if !names["native"] || !names["forceblur"] {
		t.Errorf("LoadPlugins missing expected plugins, got: %v", names)
	}
}

func TestLoadPluginsDefault(t *testing.T) {
	plugins, _ := installer.LoadPlugins(testdataDir())
	for _, p := range plugins {
		if p.Name == "native" && !p.Default {
			t.Errorf("native plugin should have Default=true")
		}
		if p.Name == "forceblur" && p.Default {
			t.Errorf("forceblur plugin should have Default=false")
		}
	}
}

func TestIsInstalledMissingBinary(t *testing.T) {
	p := installer.PluginDef{
		Detect: installer.PluginDetect{Binary: "nonexistent-binary-xyz-aether"},
	}
	if installer.IsInstalled(p) {
		t.Error("IsInstalled should return false for missing binary")
	}
}

func TestIsInstalledEmptyDetect(t *testing.T) {
	p := installer.PluginDef{Default: true}
	// default plugins have empty detect — IsInstalled returns false (they are always "available" but "detect" is not the right check)
	if installer.IsInstalled(p) {
		t.Error("IsInstalled with empty detect should return false")
	}
}

func TestSelectPluginUsesDefault(t *testing.T) {
	plugins, _ := installer.LoadPlugins(testdataDir())
	selected := installer.SelectPlugin(plugins, "blur", "", true)
	if selected.Name != "native" {
		t.Errorf("SelectPlugin with empty flag should return default, got %q", selected.Name)
	}
}

func TestSelectPluginUsesFlag(t *testing.T) {
	plugins, _ := installer.LoadPlugins(testdataDir())
	selected := installer.SelectPlugin(plugins, "blur", "forceblur", true)
	if selected.Name != "forceblur" {
		t.Errorf("SelectPlugin with flag=forceblur should return forceblur, got %q", selected.Name)
	}
}
