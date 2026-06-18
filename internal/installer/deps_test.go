package installer

import (
	"reflect"
	"testing"
)

func TestMissingPackagesReturnsOnlyAbsent(t *testing.T) {
	installed := map[string]bool{"kvantum": true, "klassy": true}
	required := []string{"kvantum", "kwin-effects-glass-git", "klassy"}
	got := MissingPackages(installed, required)
	want := []string{"kwin-effects-glass-git"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestMissingPackagesEmptyWhenAllPresent(t *testing.T) {
	installed := map[string]bool{"a": true, "b": true}
	if got := MissingPackages(installed, []string{"a", "b"}); len(got) != 0 {
		t.Fatalf("expected none, got %v", got)
	}
}
