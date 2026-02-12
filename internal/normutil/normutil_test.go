package normutil

import (
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestToNFC_EqualsNorm(t *testing.T) {
	in := "ガ" // "ガ" in NFD (KA + combining dakuten)
	if got := ToNFC(in); got != "ガ" {
		t.Fatalf("ToNFC mismatch: got=%q want=%q", got, "ガ")
	}
	if ToNFC(in) != norm.NFC.String(in) {
		t.Fatalf("ToNFC should match norm.NFC.String")
	}
}

func TestRoundTripStability(t *testing.T) {
	// "é" can be either precomposed or decomposed; ToNFC should stabilize it.
	in := "é" // 'e' + combining acute accent
	nfc := ToNFC(in)
	if nfc != "é" {
		t.Fatalf("expected precomposed é, got %q", nfc)
	}
	// Idempotent
	if ToNFC(nfc) != nfc {
		t.Fatalf("ToNFC should be idempotent")
	}
}
