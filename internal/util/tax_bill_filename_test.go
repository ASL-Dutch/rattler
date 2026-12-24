package util

import "testing"

func TestTaxBillNameWithoutBackupPrefix(t *testing.T) {
	t.Parallel()
	got := TaxBillNameWithoutBackupPrefix("202605_DI-18-AI-2026-00441622.pdf")
	want := "DI-18-AI-2026-00441622.pdf"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if TaxBillNameWithoutBackupPrefix("DI-18-AI-2026-00441622.pdf") != want {
		t.Fatal("expected unchanged for unprefixed name")
	}
}

func TestParseTaxBillBackupPrefix(t *testing.T) {
	t.Parallel()
	year, month, ok := ParseTaxBillBackupPrefix("202605_DI-18-AI-2026-00441622.pdf")
	if !ok || year != "2026" || month != "05" {
		t.Fatalf("got year=%s month=%s ok=%v", year, month, ok)
	}
	_, _, ok = ParseTaxBillBackupPrefix("DI-18-AI-2026-00441622.pdf")
	if ok {
		t.Fatal("expected no backup prefix")
	}
}

func TestIsProcessableTaxBillFileName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		want bool
	}{
		{"DI-18-AI-2026-00441622.pdf", true},
		{"202605_DI-18-AI-2026-00441622.pdf", true},
		{"/data/watch/nl/202605_DI-18-AI-2026-00441622.PDF", true},
		{"DI-09-AI-2026-00441622.pdf", false},
		{"202605_DI-09-AI-2026-00441622.pdf", false},
		{"OOLU9464205_18_1779931949679.PDF", false},
		{"", false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := IsProcessableTaxBillFileName(tc.name)
			if got != tc.want {
				t.Fatalf("IsProcessableTaxBillFileName(%q) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}
