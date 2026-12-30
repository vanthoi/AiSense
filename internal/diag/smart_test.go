package diag

import "testing"

func TestParseSmart(t *testing.T) {
	for _, c := range []struct{ in, health string }{
		{`{"model_name":"X","smart_status":{"passed":true},"temperature":{"current":35},"power_on_time":{"hours":100}}`, "good"},
		{`{"smart_status":{"passed":true},"ata_smart_attributes":{"table":[{"id":5,"raw":{"value":8}}]}}`, "watch"},
		{`{"smart_status":{"passed":false}}`, "failing"},
		{`{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"percentage_used":95}}`, "watch"},
		{`{"model_name":"VMware Virtual S"}`, ""},
	} {
		var d Disk
		if err := parseSmart([]byte(c.in), &d); err != nil || d.Health != c.health {
			t.Error(c.in, d, err)
		}
	}
	var d Disk
	if parseSmart([]byte("no"), &d) == nil {
		t.Error("accepted")
	}
}
