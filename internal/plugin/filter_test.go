package plugin

import "testing"

func TestFilterAndForm(t *testing.T) {
	good := Filter{Port: 5353, Devices: []string{"aa:bb:cc:00:00:01", "10.77.0.2", "fd00::2"}}
	if err := good.check(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Filter{{Port: 22}, {Port: 8443}, {Port: 5353, Devices: []string{"x"}}, {Port: 5353, Cut: []string{"0.0.0.0"}}, {Port: 5353, Cut: []string{"1.2.3.4 }; drop"}}} {
		if bad.check() == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
	form := Block{Type: "form", ID: "save", Key: "c1", Submit: "Save", Fields: []Field{
		{Key: "on", Label: "On", Type: "check"}, {Key: "from", Label: "From", Type: "time"},
		{Key: "apps", Label: "Apps", Type: "many", Options: []Choice{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}}}}
	if !form.valid() {
		t.Fatal("the form is refused")
	}
	for v, want := range map[*map[string]string]bool{
		{"on": "true", "from": "21:00", "apps": "a,b"}: true,
		{"apps": ""}:      true,
		{"apps": "a,zzz"}: false,
		{"from": "25:00"}: false,
		{"on": "yes"}:     false,
		{"other": "x"}:    false,
	} {
		if form.answers(*v) != want {
			t.Errorf("%v: want %v", *v, want)
		}
	}
}
