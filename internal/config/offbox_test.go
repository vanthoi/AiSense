package config

import "testing"

// A pasted section may only name services that talk to a server.
func TestParseRclone(t *testing.T) {
	ok := "[drive]\ntype = drive\nscope = drive.file\ntoken = {\"access_token\":\"a\",\"refresh_token\":\"b\"}\n"
	if kv, err := ParseRclone(ok); err != nil || len(kv) != 3 {
		t.Fatal(kv, err)
	}
	for _, s := range []string{
		"type = local", "type = sftp\nssh = id", "type = drive\nservice_account_file = /etc/shadow",
		"type = s3\nenv_auth = true", "type = drive\n[two]\ntype = drive", "type = webdav\nbearer_token_command = id",
		"token = x", "type = alias\nremote = /etc", "nonsense",
	} {
		if _, err := ParseRclone(s); err == nil {
			t.Error("accepted:", s)
		}
	}
}
