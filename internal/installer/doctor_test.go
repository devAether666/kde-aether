package installer

import "testing"

func TestDiagnoseFlagsWidgetStyleMismatch(t *testing.T) {
	live := map[string]string{
		"widgetStyle":  "Klassy", // wrong
		"colorScheme":  "Aether-Dark",
		"plasmaTheme":  "Aether-Dark",
		"decoration":   "__aurorae__svg__Aether-Dark",
		"kvantumTheme": "Aether-Dark",
		"gtkTheme":     "Aether-Dark",
		"blurEffect":   "/usr/lib/qt6/plugins/kwin/effects/plugins/forceblur.so",
	}
	checks := Diagnose(live)
	var ws *Check
	for i := range checks {
		if checks[i].Name == "Qt widget style (Kvantum)" {
			ws = &checks[i]
		}
	}
	if ws == nil {
		t.Fatal("no widgetStyle check produced")
	}
	if ws.Pass {
		t.Fatalf("expected FAIL for widgetStyle=Klassy, got pass")
	}
}

func TestDiagnoseAllGreen(t *testing.T) {
	live := map[string]string{
		"widgetStyle": "kvantum", "colorScheme": "Aether-Dark",
		"plasmaTheme": "Aether-Dark", "decoration": "__aurorae__svg__Aether-Dark",
		"kvantumTheme": "Aether-Dark", "gtkTheme": "Aether-Dark",
		"blurEffect": "/path/forceblur.so",
	}
	for _, c := range Diagnose(live) {
		if c.Critical && !c.Pass {
			t.Fatalf("expected all critical green, %s failed (got %q)", c.Name, c.Got)
		}
	}
}
