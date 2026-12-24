package config

import "testing"

func TestDefaultArchiveSourcesFromEnabledWatchers(t *testing.T) {
	c := &AppConfig{
		Storage: ServiceDirs{
			NL: CountryDirs{TaxBillOriginal: "orig-nl", TaxBillBackup: "bak-nl", Export: "exp-nl"},
			BE: CountryDirs{TaxBillOriginal: "orig-be", TaxBillBackup: "bak-be", Export: "exp-be"},
		},
		Watchers: WatchersConfig{
			Pdf: PdfWatchConfig{
				Enabled: true,
				NL:      CountryWatchConfig{Enabled: true},
				BE:      CountryWatchConfig{Enabled: false},
			},
			Export: ExportWatchConfig{
				Enabled: true,
				NL:      CountryWatchConfig{Enabled: true},
				BE:      CountryWatchConfig{Enabled: false},
			},
		},
	}
	applyArchiveDefaults(c)
	if len(c.Archive.Sources) != 2 {
		t.Fatalf("got %d sources: %+v", len(c.Archive.Sources), c.Archive.Sources)
	}
	if c.Archive.Sources[0].ID != "tax-bill-nl" || c.Archive.Sources[1].ID != "export-nl" {
		t.Fatalf("unexpected sources: %+v", c.Archive.Sources)
	}
}

func TestExplicitArchiveSourcesKept(t *testing.T) {
	c := &AppConfig{
		Archive: ArchiveConfig{
			Sources: []ArchiveSource{{ID: "tax-bill-nl", Kind: "tax-bill", Country: "NL"}},
		},
		Watchers: WatchersConfig{
			Pdf:    PdfWatchConfig{Enabled: true, NL: CountryWatchConfig{Enabled: true}, BE: CountryWatchConfig{Enabled: true}},
			Export: ExportWatchConfig{Enabled: true, NL: CountryWatchConfig{Enabled: true}, BE: CountryWatchConfig{Enabled: true}},
		},
		Storage: ServiceDirs{
			NL: CountryDirs{TaxBillBackup: "bak-nl", Export: "exp-nl"},
			BE: CountryDirs{TaxBillBackup: "bak-be", Export: "exp-be"},
		},
	}
	applyArchiveDefaults(c)
	if len(c.Archive.Sources) != 1 || c.Archive.Sources[0].ID != "tax-bill-nl" {
		t.Fatalf("explicit sources overwritten: %+v", c.Archive.Sources)
	}
}
