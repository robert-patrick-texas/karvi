package inventory

import (
	"strings"
	"testing"
)

// TestPlatformNotSetStaysBlank: a direct
// target without a platform and a device validated without one keep a blank
// platform (not set); the planner resolves it, not the model.
func TestPlatformNotSetStaysBlank(t *testing.T) {
	d := Direct("r1", "", "", 0)
	if d.Platform != "" || d.Transport != "system" {
		t.Fatalf("direct: %+v", d)
	}
	if err := d.Validate(); err != nil || d.Platform != "" {
		t.Fatalf("validate: %v %+v", err, d)
	}
	if got := Direct("r1", " Cisco_IOS ", "", 0).Platform; got != "cisco_ios" {
		t.Fatalf("set platform: %q", got)
	}
}

// TestAMadeIDIsASCII: the ID made for a device that has none is its name in
// lower case, each character beyond ASCII written as its code, alike for a
// direct target and an inventory row. A name in ASCII keeps every character,
// two names never share an ID, and an ID that a site gives stays as given.
func TestAMadeIDIsASCII(t *testing.T) {
	for name, want := range map[string]string{
		"Router1":                     "name:router1",
		`rtr"'1'`:                     `name:rtr"'1'`,
		"RTR\u00c91":                  `name:rtr\u00e91`,
		"rtr\u1f600":                  `name:rtr\u1f600`,
		"rtr\U0001f600":               `name:rtr\U0001f600`,
		"rtr\xe91":                    "name:rtr\ufffd1", // not UTF-8: the plan refuses it
		strings.Repeat("\u00e9", 255): "name:" + strings.Repeat(`\u00e9`, 255),
	} {
		row := Device{Name: name}
		if err := row.Validate(); err != nil || row.ID != want {
			t.Errorf("%q: a row's ID %q, want %q: %v", name, row.ID, want, err)
		}
		if got := Direct(name, "", "", 0).ID; got != want {
			t.Errorf("%q: a direct target's ID %q, want %q", name, got, want)
		}
	}
	given := Device{ID: "RTR\u00c91", Name: "router1"}
	if err := given.Validate(); err != nil || given.ID != "RTR\u00c91" {
		t.Errorf("an ID that a site gives: %q %v", given.ID, err)
	}
}
