package validation

import (
	"errors"
	"net/url"
	"testing"
)

func TestParseID(t *testing.T) {
	valid := map[string]int64{"1": 1, "42": 42, "9223372036854775807": 9223372036854775807}
	for in, want := range valid {
		got, err := ParseID(in)
		if err != nil || got != want {
			t.Errorf("ParseID(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	invalid := []string{"", "0", "-1", "+1", "007", "abc", "1.5", "1e3", " 1", "1 ", "9223372036854775808", "12345678901234567890"}
	for _, in := range invalid {
		_, err := ParseID(in)
		var ve *Error
		if !errors.As(err, &ve) {
			t.Errorf("ParseID(%q) should return a validation error, got %v", in, err)
		}
	}
}

func TestParsePagination(t *testing.T) {
	p, err := ParsePagination(url.Values{})
	if err != nil || p.Page != 1 || p.PageSize != DefaultPageSize || p.Offset() != 0 {
		t.Fatalf("defaults: %+v %v", p, err)
	}
	p, err = ParsePagination(url.Values{"page": {"3"}, "page_size": {"10"}})
	if err != nil || p.Offset() != 20 {
		t.Fatalf("page 3 size 10: %+v %v", p, err)
	}
	bad := []url.Values{
		{"page": {"0"}}, {"page": {"-1"}}, {"page": {"x"}}, {"page": {"1", "2"}},
		{"page_size": {"0"}}, {"page_size": {"101"}}, {"page": {"100001"}},
	}
	for _, q := range bad {
		if _, err := ParsePagination(q); err == nil {
			t.Errorf("ParsePagination(%v) should fail", q)
		}
	}
}
