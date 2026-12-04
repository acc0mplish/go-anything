package usecase

import "testing"

func TestParseExtraInputsSkipsByteOrderMark(t *testing.T) {
	values, err := ParseExtraInputs(append([]byte("\xef\xbb\xbf"), []byte("one\ntwo\n")...))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(values) != 2 || values[0] != "one" {
		t.Fatalf("a UTF-8 BOM is not part of the first value: %q", values)
	}
	if _, err := ParseExtraInputs(append([]byte("\xef\xbb\xbf"), []byte(`["a"]`)...)); err != nil {
		t.Fatalf("a BOM before a JSON array must not break the parse: %v", err)
	}
}
