package nic

import "testing"

func TestParseModule(t *testing.T) {
	m := parseModule(`	Vendor PN                                 : SFP+ONU-XGSPON
	Laser output power                        : 3.7019 mW / 5.68 dBm
	Receiver signal average optical power     : 0.0057 mW / -22.44 dBm
	Module temperature                        : 56.63 degrees C / 133.94 degrees F
	Laser rx power low warning                : On
	Laser rx power low alarm                  : Off
	Laser rx power low warning threshold      : 0.0010 mW / -30.00 dBm
`)
	if m.Part != "SFP+ONU-XGSPON" || m.Temp == nil || *m.Temp != 56.63 || m.RxPower == nil || *m.RxPower != -22.44 || m.TxPower == nil || *m.TxPower != 5.68 {
		t.Fatalf("%+v", m)
	}
	if len(m.Alarms) != 1 || m.Alarms[0] != "Laser rx power low warning" {
		t.Errorf("alarms %q", m.Alarms)
	}
	if n := parseModule("\tReceiver signal average optical power     : 0.0000 mW / -inf dBm\n"); n.RxPower != nil {
		t.Error("no light is not a number")
	}
}
