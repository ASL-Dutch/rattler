package service

import (
	"encoding/json"
	"strings"
	"testing"

	"sysafari.com/softpak/rattler/internal/util"
)

func TestTaxBillExportInfo_JSONCamelCase(t *testing.T) {
	info := &util.TaxPdfMededelingen{
		FileName:       "MEDUWH527568_18_1779340003338.PDF",
		JobNo:          "527568",
		ParseSuccess:   true,
		MessageType:    "CCTAXA",
		ContactOffice:  "NL000074",
		BankAccount:    "NL04INGB0000361564",
		Reference:      "1266700000098527",
		AmountRaw:      "994,38",
		AmountStandard: "994.38",
		RawSectionText: "Mededelingen",
	}
	payload := TaxBillExportInfo{
		Type:           TaxBillInfoType,
		FileName:       info.FileName,
		DeclareCountry: "NL",
		TaxBill:        info,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)

	for _, bad := range []string{`"FileName"`, `"CustomsId"`, `"MessageType"`, `"JobNo"`, `"ParseSuccess"`} {
		if strings.Contains(s, bad) {
			t.Fatalf("unexpected PascalCase key %s in %s", bad, s)
		}
	}
	for _, good := range []string{`"fileName"`, `"jobNo"`, `"parseSuccess"`, `"messageType"`, `"taxBill"`} {
		if !strings.Contains(s, good) {
			t.Fatalf("missing camelCase key %s in %s", good, s)
		}
	}
}
