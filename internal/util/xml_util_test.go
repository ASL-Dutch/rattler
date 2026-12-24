package util

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func decodeCharData(t *testing.T, xmlContent string) string {
	t.Helper()
	decoder := xml.NewDecoder(strings.NewReader(xmlContent))
	decoder.CharsetReader = CharsetReader
	var chars []string
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("parse XML: %v", err)
		}
		if cd, ok := tok.(xml.CharData); ok {
			s := strings.TrimSpace(string(cd))
			if s != "" {
				chars = append(chars, s)
			}
		}
	}
	return strings.Join(chars, "")
}

func TestCharsetReader_ISO88591(t *testing.T) {
	// é in ISO-8859-1 is byte 0xE9
	xmlContent := "<?xml version=\"1.0\" encoding=\"ISO88591\"?><root>caf\xE9</root>"
	got := decodeCharData(t, xmlContent)
	if got != "café" {
		t.Fatalf("expected café, got %q", got)
	}
}

func TestCharsetReader_ISO8859_1(t *testing.T) {
	xmlContent := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><root>ok</root>"
	if !isValidXML(xmlContent) {
		t.Fatal("ISO-8859-1 declaration should parse as valid XML")
	}
}

func TestCompressXML_ISO88591(t *testing.T) {
	raw := "<?xml version=\"1.0\" encoding=\"ISO88591\"?><root><item>  value  </item></root>"
	out := CompressXML(raw)
	if !isValidXML(out) {
		t.Fatalf("compressed XML should remain well-formed, got: %s", out)
	}
}
