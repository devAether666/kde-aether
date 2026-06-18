package tokens

import "testing"

func TestConcentricRadiusScale(t *testing.T) {
	raw, err := Load("../../tokens", "dark", "blue")
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := LoadConfig("../../config", "", nil)
	res, err := Resolve(MergeOverrides(raw, cfg))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"radius.window": "12", "radius.md": "10", "radius.sm": "7",
	}
	for k, v := range want {
		if res[k] != v {
			t.Errorf("%s = %q, want %q", k, res[k], v)
		}
	}
	// concentric: window >= md >= sm
	if !(res["radius.window"] >= res["radius.md"]) {
		t.Errorf("non-concentric: window %s < md %s", res["radius.window"], res["radius.md"])
	}
}
