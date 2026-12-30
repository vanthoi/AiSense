package notify

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"testing"
	"time"
)

// A mail program gets the file back byte for byte.
func TestAttachment(t *testing.T) {
	data := bytes.Repeat([]byte("sealed backup\x00\xff"), 500)
	m, err := netmail.ReadMessage(bytes.NewReader(attachment("fw@example.com", []string{"me@example.com"}, "Backup", "Attached.", "aisense-x.aisense-backup", data, time.Now())))
	if err != nil {
		t.Fatal(err)
	}
	_, p, _ := mime.ParseMediaType(m.Header.Get("Content-Type"))
	r := multipart.NewReader(m.Body, p["boundary"])
	r.NextPart()
	part, err := r.NextPart()
	if err != nil || part.FileName() != "aisense-x.aisense-backup" {
		t.Fatal(err)
	}
	got, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, part))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal("the file is not the same", err)
	}
}
