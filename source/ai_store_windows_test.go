package main

import (
	"bytes"
	"testing"
)

func TestDPAPIRoundTrip(t *testing.T) {
	plain := []byte("Second Memory test credential only")
	encrypted, e := protectAI(plain, false)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(encrypted, plain) {
		t.Fatal("plaintext in encrypted value")
	}
	decoded, e := protectAI(encrypted, true)
	if e != nil || !bytes.Equal(plain, decoded) {
		t.Fatalf("DPAPI round trip failed: %v", e)
	}
}
