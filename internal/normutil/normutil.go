package normutil

import "golang.org/x/text/unicode/norm"

// ToNFC normalizes a string to NFC form.
// Use this before comparisons, persistence (DB keys), or path handling across OSes.
func ToNFC(s string) string { return norm.NFC.String(s) }

// ToNFD normalizes a string to NFD form.
func ToNFD(s string) string { return norm.NFD.String(s) }
