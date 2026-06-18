package installer

import "testing"

func TestBaseActivationKeysSetKvantumWidgetStyle(t *testing.T) {
	got := BaseActivationKeys()
	want := [4]string{"kdeglobals", "KDE", "widgetStyle", "kvantum"}
	for _, e := range got {
		if e == want {
			return
		}
	}
	t.Fatalf("BaseActivationKeys() missing %v", want)
}
