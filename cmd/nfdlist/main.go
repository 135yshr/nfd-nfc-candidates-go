package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/unicode/runenames"
)

type rng struct{ lo, hi rune }

type Candidate struct {
	Codepoint string `json:"codepoint"`
	Char      string `json:"char"`
	Name      string `json:"name"`
	NFC       string `json:"nfc"`
	NFD       string `json:"nfd"`
	NFCLen    int    `json:"nfc_len"`
	NFDLen    int    `json:"nfd_len"`
}

func main() {
	block := flag.String("block", "japanese", "japanese|latin1|latinext|hangul|all")
	limit := flag.Int("limit", 0, "max output rows (0=unlimited)")
	format := flag.String("format", "tsv", "tsv|json|csv")
	out := flag.String("out", "", "output file (default stdout)")
	flag.Parse()

	var ranges []rng
	switch *block {
	case "japanese":
		ranges = []rng{
			{0x3040, 0x309F}, // Hiragana
			{0x30A0, 0x30FF}, // Katakana
			{0x31F0, 0x31FF}, // Katakana Phonetic Extensions
		}
	case "latin1":
		ranges = []rng{{0x00A0, 0x00FF}} // Latin-1 Supplement
	case "latinext":
		ranges = []rng{
			{0x0100, 0x017F}, // Latin Extended-A
			{0x0180, 0x024F}, // Latin Extended-B
			{0x1E00, 0x1EFF}, // Latin Extended Additional
		}
	case "hangul":
		ranges = []rng{{0xAC00, 0xD7A3}} // Hangul Syllables (11,172)
	case "all":
		ranges = []rng{
			{0x00A0, 0x00FF},
			{0x0100, 0x024F},
			{0x1E00, 0x1EFF},
			{0x3040, 0x309F},
			{0x30A0, 0x30FF},
			{0x31F0, 0x31FF},
			{0xAC00, 0xD7A3},
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown -block:", *block)
		os.Exit(2)
	}

	var w *os.File
	if *out == "" {
		w = os.Stdout
	} else {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "create:", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	cands := make([]Candidate, 0, 256)
	count := 0
	for _, r := range ranges {
		for cp := r.lo; cp <= r.hi; cp++ {
			if !utf8.ValidRune(cp) {
				continue
			}
			s := string(cp)
			nfc := norm.NFC.String(s)
			nfd := norm.NFD.String(s)
			if nfc != nfd {
				cands = append(cands, Candidate{
					Codepoint: fmt.Sprintf("U+%04X", cp),
					Char:      s,
					Name:      runenames.Name(cp),
					NFC:       nfc,
					NFD:       nfd,
					NFCLen:    utf8.RuneCountInString(nfc),
					NFDLen:    utf8.RuneCountInString(nfd),
				})
				count++
				if *limit > 0 && count >= *limit {
					goto OUTPUT
				}
			}
		}
	}

OUTPUT:
	switch *format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(cands); err != nil {
			fmt.Fprintln(os.Stderr, "json encode:", err)
			os.Exit(1)
		}
	case "csv":
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"codepoint", "char", "name", "nfc_len", "nfd_len", "nfc", "nfd"})
		for _, c := range cands {
			_ = cw.Write([]string{c.Codepoint, c.Char, c.Name, fmt.Sprint(c.NFCLen), fmt.Sprint(c.NFDLen), c.NFC, c.NFD})
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			fmt.Fprintln(os.Stderr, "csv:", err)
			os.Exit(1)
		}
	case "tsv":
		// simple header + rows
		fmt.Fprintln(w, "U+CODE	CHAR	NAME	NFC_LEN	NFD_LEN	NFD_DECOMP")
		for _, c := range cands {
			fmt.Fprintf(w, "%s	%s	%s	%d	%d	%q", c.Codepoint, c.Char, c.Name, c.NFCLen, c.NFDLen, c.NFD)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown -format:", *format)
		os.Exit(2)
	}
}
