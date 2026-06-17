package installer_test

import (
	"testing"

	"aether.dev/kde/internal/installer"
)

func TestParseKCSRC(t *testing.T) {
	input := []byte(`
[Windeco]
ButtonShape=Circle
CornerRadius=16
DrawHighlightLine=false

; comment line
# another comment
[OtherGroup]
SomeKey=SomeValue
`)
	result := installer.ParseKCSRC(input)
	if len(result) != 4 {
		t.Fatalf("ParseKCSRC returned %d entries, want 4: %v", len(result), result)
	}
	expect := [][3]string{
		{"Windeco", "ButtonShape", "Circle"},
		{"Windeco", "CornerRadius", "16"},
		{"Windeco", "DrawHighlightLine", "false"},
		{"OtherGroup", "SomeKey", "SomeValue"},
	}
	for i, got := range result {
		if got != expect[i] {
			t.Errorf("result[%d] = %v, want %v", i, got, expect[i])
		}
	}
}

func TestParseKCSRCEmpty(t *testing.T) {
	if got := installer.ParseKCSRC([]byte("")); len(got) != 0 {
		t.Errorf("ParseKCSRC empty input returned %d entries, want 0", len(got))
	}
}

func TestParseKCSRCColorValues(t *testing.T) {
	input := []byte(`[Windeco]
ButtonOverrideColorsActiveClose=#FF5F57
OutlineColor=#FFFFFF
`)
	result := installer.ParseKCSRC(input)
	if len(result) != 2 {
		t.Fatalf("want 2 entries, got %d: %v", len(result), result)
	}
	if result[0][2] != "#FF5F57" {
		t.Errorf("color value not preserved: %q", result[0][2])
	}
}
