package installer

import "testing"

func TestDockPanelConfigFloatingEnlarged(t *testing.T) {
	c := DockPanelConfig()
	if c["floating"] != "1" {
		t.Errorf("floating=%q want 1", c["floating"])
	}
	if c["thickness"] != "60" {
		t.Errorf("thickness=%q want 60", c["thickness"])
	}
	if c["iconSize"] != "48" {
		t.Errorf("iconSize=%q want 48", c["iconSize"])
	}
	if c["alignment"] != "center" {
		t.Errorf("alignment=%q want center", c["alignment"])
	}
}

// PanelContainmentIDs must find horizontal-panel containments (formfactor=2)
// in an appletsrc and ignore desktop containments (formfactor=0).
func TestPanelContainmentIDsFindsHorizontalPanels(t *testing.T) {
	src := `[Containments][1]
formfactor=0
plugin=org.kde.plasma.folder

[Containments][196]
formfactor=2
location=4
plugin=org.kde.panel

[Containments][196][Applets][200]
formfactor=2
plugin=org.kde.plasma.systemtray

[Containments][196][General]
formfactor=2

[Containments][239]
formfactor=2
location=4
plugin=org.kde.panel
`
	ids := PanelContainmentIDs([]byte(src))
	if len(ids) != 2 || ids[0] != "196" || ids[1] != "239" {
		t.Fatalf("got %v want [196 239] (nested [Applets]/[General] formfactor=2 must be ignored)", ids)
	}
}
