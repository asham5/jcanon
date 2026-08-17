package canon

import (
	"testing"
)

func TestSortsKeysAtEveryDepth(t *testing.T) {
	input := []byte(`{"z":1,"a":{"y":2,"x":[{"b":3,"a":4}]}}`)
	want := `{"a":{"x":[{"a":4,"b":3}],"y":2},"z":1}`
	got, err := Canonicalize(input)
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestNormalizesNumbers(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"1.2300", "1.23"},
		{"1e2", "100"},
		{"-0.0", "0"},
		{"0.0010", "0.001"},
		{"100", "100"},
		{"12.5e-1", "1.25"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := NormalizeNumber(tc.in)
			if err != nil {
				t.Fatalf("NormalizeNumber(%q): %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeNumber(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestCanonicalizeRejectsTrailingData(t *testing.T) {
	if _, err := Canonicalize([]byte(`{} {}`)); err == nil {
		t.Fatal("expected error for trailing data")
	}
}

func TestCanonicalizeRejectsOutOfRangeExponent(t *testing.T) {
	if _, err := Canonicalize([]byte(`{"n":1e999999}`)); err == nil {
		t.Fatal("expected error for out-of-range exponent")
	}
}
