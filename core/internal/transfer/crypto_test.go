package transfer

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"testing"
)

func TestPortableFrames(t *testing.T) {
	data := make([]byte, 2*frameSize+135)
	if _, err := rand.Read(data); err != nil {
		t.Fatal(err)
	}
	const pw = "Passphrase for round trip"
	var encrypted, plain bytes.Buffer
	if err := seal(&encrypted, bytes.NewReader(data), pw); err != nil {
		t.Fatal(err)
	}
	if err := unseal(&plain, bytes.NewReader(encrypted.Bytes()), pw); err != nil || !bytes.Equal(plain.Bytes(), data) {
		t.Fatal("large backup failed", err)
	}
	start := len(header) + 16
	length := 4 + 12 + frameSize + 16
	b := encrypted.Bytes()
	copy(b[start:start+length], b[start+length:start+2*length])
	if err := unseal(io.Discard, bytes.NewReader(b), pw); !errors.Is(err, ErrUnlock) {
		t.Fatal("reordered frames accepted", err)
	}
}
