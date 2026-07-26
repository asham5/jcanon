package canon

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

const maxScale = 10000

var ErrTrailing = errors.New("trailing data after JSON value")
var ErrNumber = errors.New("invalid JSON number")

func Canonicalize(data []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if err := requireEOF(dec); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := writeValue(&out, value); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func requireEOF(dec *json.Decoder) error {
	var extra any
	err := dec.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("decode trailing: %w", err)
	}
	return ErrTrailing
}

func writeValue(out *bytes.Buffer, value any) error {
	switch v := value.(type) {
	case nil:
		out.WriteString("null")
	case bool:
		if v {
			out.WriteString("true")
		} else {
			out.WriteString("false")
		}
	case string:
		encoded, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("encode string: %w", err)
		}
		out.Write(encoded)
	case json.Number:
		normalized, err := NormalizeNumber(string(v))
		if err != nil {
			return err
		}
		out.WriteString(normalized)
	case []any:
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteByte(',')
			}
			if err := writeValue(out, item); err != nil {
				return err
			}
		}
		out.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		out.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				out.WriteByte(',')
			}
			encodedKey, err := json.Marshal(key)
			if err != nil {
				return fmt.Errorf("encode key: %w", err)
			}
			out.Write(encodedKey)
			out.WriteByte(':')
			if err := writeValue(out, v[key]); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	default:
		return fmt.Errorf("unsupported value type %T", value)
	}
	return nil
}

func NormalizeNumber(raw string) (string, error) {
	if raw == "" {
		return "", ErrNumber
	}
	s := raw
	negative := false
	if s[0] == '-' {
		negative = true
		s = s[1:]
	} else if s[0] == '+' {
		return "", fmt.Errorf("%w: leading plus", ErrNumber)
	}
	exponent := 0
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		expPart := s[i+1:]
		parsed, err := strconv.Atoi(expPart)
		if err != nil {
			return "", fmt.Errorf("%w: bad exponent %q", ErrNumber, expPart)
		}
		exponent = parsed
		s = s[:i]
	}
	integerPart := s
	fractionPart := ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		integerPart = s[:i]
		fractionPart = s[i+1:]
		if fractionPart == "" {
			return "", fmt.Errorf("%w: missing fractional digits", ErrNumber)
		}
	}
	if integerPart == "" || !allDigits(integerPart) || !allDigits(fractionPart) {
		return "", fmt.Errorf("%w: %q", ErrNumber, raw)
	}
	digits := strings.TrimLeft(integerPart+fractionPart, "0")
	if digits == "" {
		return "0", nil
	}
	scale64 := int64(len(fractionPart)) - int64(exponent)
	for len(digits) > 1 && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
		scale64--
	}
	if scale64 > maxScale || scale64 < -maxScale {
		return "", fmt.Errorf("%w: exponent out of range", ErrNumber)
	}
	scale := int(scale64)
	var b strings.Builder
	if negative {
		b.WriteByte('-')
	}
	if scale <= 0 {
		b.WriteString(digits)
		b.WriteString(strings.Repeat("0", -scale))
	} else if len(digits) > scale {
		b.WriteString(digits[:len(digits)-scale])
		b.WriteByte('.')
		b.WriteString(digits[len(digits)-scale:])
	} else {
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", scale-len(digits)))
		b.WriteString(digits)
	}
	return b.String(), nil
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
