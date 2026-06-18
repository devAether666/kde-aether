package installer

import (
	"strings"
	"testing"
)

func TestGtkSettingsINIContainsThemeName(t *testing.T) {
	out := gtkSettingsINI("Aether-Dark")
	if !strings.Contains(out, "[Settings]") {
		t.Fatalf("missing [Settings] header:\n%s", out)
	}
	if !strings.Contains(out, "gtk-theme-name=Aether-Dark") {
		t.Fatalf("missing gtk-theme-name:\n%s", out)
	}
	if !strings.Contains(out, "gtk-application-prefer-dark-theme=true") {
		t.Fatalf("missing dark-theme pref:\n%s", out)
	}
}
