package util

import (
	"fmt"
	"testing"
)

func TestEuropeanAmountToStandard(t *testing.T) {
	t.Parallel()
	cases := []struct {
		raw  string
		want string
	}{
		{"609,22", "609.22"},
		{"1.102,84", "1102.84"},
		{"1.234,56", "1234.56"},
		{"12.345.678,90", "12345678.90"},
		{"609.22", "609.22"},
		{"0,5", "0.50"},
		{"1000", "1000.00"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()
			got, err := EuropeanAmountToStandard(tc.raw)
			if err != nil {
				t.Fatalf("EuropeanAmountToStandard(%q): %v", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractBedragFromBlock(t *testing.T) {
	t.Parallel()
	block := `Mededelingen
Bericht: CCTAXAContact kantoor: NL000074
Bankrekening: NL04INGB0000361564
Referentie: 2266700000102164
Bedrag: 1.102,84`

	raw := extractBedragRaw(block)
	fmt.Println(raw)
	if raw != "1.102,84" {
		t.Fatalf("amount raw: got %q, want %q", raw, "1.102,84")
	}
	std, err := EuropeanAmountToStandard(raw)
	if err != nil {
		t.Fatalf("EuropeanAmountToStandard: %v", err)
	}
	if std != "1102.84" {
		t.Fatalf("amount standard: got %q, want %q", std, "1102.84")
	}
}

func TestExtractBedragFormats(t *testing.T) {
	t.Parallel()
	cases := []struct {
		block string
		want  string
	}{
		{"Bedrag: 609,22", "609,22"},
		{"Bedrag: 1.102,84", "1.102,84"},
		{"Bedrag: 12.345,67", "12.345,67"},
		{"Bedrag: 100,00", "100,00"},
		{"Bedrag: 609.22\n", "609.22"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			raw := extractBedragRaw(tc.block)
			if raw != tc.want {
				t.Fatalf("got %q, want %q", raw, tc.want)
			}
		})
	}
}
