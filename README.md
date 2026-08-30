# jcanon

Small Go CLI for canonical JSON serialization. It is intended for stable diffs in CSV export fixtures, cache keys, and test vectors where object order and numeric spelling should not drift.

## Behavior

- Objects are emitted with lexicographically sorted keys at every depth.
- Arrays preserve input order.
- Numbers are parsed with `json.Number` and rewritten as normalized decimal strings: no exponent, no leading plus, no trailing fractional zeros, and `-0` becomes `0`.
- Strings use Go's JSON escaping and remain valid JSON.
- Input must contain exactly one JSON value; trailing data is rejected.

## Usage

```
go install github.com/asham5/jcanon@latest
jcanon input.json --out canonical.json
jcanon - --out -
```

`--out -` writes to stdout. The input path `-` reads from stdin. Output is compact and ends with a newline.

Example:

```
$ printf '{"b":1.20,"a":[1e2,-0.0]}' | jcanon -
{"a":[100,0],"b":1.2}
```

## Limits

The canonical form is deliberately simple rather than a standards profile. Very large exponents are rejected to bound memory use, and duplicate object keys are collapsed by the Go decoder using the last value. The tool does not preserve whitespace or key order from the source.

## Tests

```
go test ./...
```
