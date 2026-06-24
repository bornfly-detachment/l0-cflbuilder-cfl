package cfl

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

type RawBytes []byte

func (b *RawBytes) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*b = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		switch {
		case strings.HasPrefix(s, "base64:"):
			dec, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, "base64:"))
			if err != nil {
				return err
			}
			*b = dec
		case strings.HasPrefix(s, "hex:"):
			dec, err := hex.DecodeString(strings.TrimPrefix(s, "hex:"))
			if err != nil {
				return err
			}
			*b = dec
		default:
			*b = []byte(s)
		}
		return nil
	}
	var nums []int
	if err := json.Unmarshal(data, &nums); err == nil {
		out := make([]byte, len(nums))
		for i, n := range nums {
			if n < 0 || n > 255 {
				return fmt.Errorf("byte[%d] out of range", i)
			}
			out[i] = byte(n)
		}
		*b = out
		return nil
	}
	return errors.New("bytes must be string, base64:<data>, hex:<data>, or byte array")
}

func (b RawBytes) MarshalJSON() ([]byte, error) { return json.Marshal(string(b)) }

type SnapshotPoint struct {
	Value float64 `json:"value"`
	Ts    int64   `json:"ts"`
}

func Run[T any, O any](eval func(T, time.Time) (O, string, error)) {
	start := time.Now().UTC()
	body, err := io.ReadAll(os.Stdin)
	if err != nil {
		writeFatal("fail", "read stdin: "+err.Error())
	}
	var in T
	if err := json.Unmarshal(body, &in); err != nil {
		writeFatal("fail", "decode input: "+err.Error())
	}
	out, verdict, err := eval(in, start)
	if err != nil {
		writeFatal(verdictOr(verdict, "fail"), err.Error())
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(SanitizeJSON(out)); err != nil {
		os.Exit(1)
	}
	os.Exit(ExitCode(verdict))
}

func verdictOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func writeFatal(verdict, msg string) {
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"verdict": verdict, "error": msg})
	os.Exit(ExitCode(verdict))
}

func SanitizeJSON(v any) any {
	return sanitizeValue(reflect.ValueOf(v))
}

func sanitizeValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		return sanitizeValue(v.Elem())
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil
		}
		return f
	case reflect.String:
		return v.String()
	case reflect.Bool:
		return v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint()
	case reflect.Slice, reflect.Array:
		out := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			out[i] = sanitizeValue(v.Index(i))
		}
		return out
	case reflect.Map:
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[fmt.Sprint(k.Interface())] = sanitizeValue(v.MapIndex(k))
		}
		return out
	case reflect.Struct:
		out := map[string]any{}
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" {
				continue
			}
			name := f.Name
			if tag := f.Tag.Get("json"); tag != "" {
				name = strings.Split(tag, ",")[0]
				if name == "-" {
					continue
				}
			}
			out[name] = sanitizeValue(v.Field(i))
		}
		return out
	default:
		return v.Interface()
	}
}

func ExitCode(verdict string) int {
	switch verdict {
	case "pass", "warn", "approved", "partial":
		return 0
	case "n/a", "needs-human", "pending":
		return 2
	case "fail", "block", "rejected", "timed_out":
		return 1
	default:
		return 1
	}
}

func LatencyMs(start time.Time) int64 { return time.Since(start).Milliseconds() }

func SHA256Ref(data []byte) string {
	h := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(h[:])
}

func SHA512Ref(data []byte) string {
	h := sha512.Sum512(data)
	return "sha512:" + hex.EncodeToString(h[:])
}

func EvidenceHash(v any) string {
	b, _ := json.Marshal(v)
	return SHA256Ref(b)
}

func MustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func Round(v float64, places int) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return v
	}
	m := math.Pow10(places)
	return math.Round(v*m) / m
}

func SafeRatio(num, den float64) float64 {
	if den == 0 {
		return math.NaN()
	}
	return num / den
}

func Clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return v
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func StringSet(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func SortedKeys[M ~map[string]V, V any](m M) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func GetPath(v any, path string) (any, bool) {
	if path == "" || path == "$" {
		return v, true
	}
	path = strings.TrimPrefix(path, "$.")
	path = strings.TrimPrefix(path, "$")
	path = strings.TrimPrefix(path, ".")
	if path == "" {
		return v, true
	}
	parts := splitPath(path)
	cur := v
	for _, p := range parts {
		switch c := cur.(type) {
		case map[string]any:
			var ok bool
			cur, ok = c[p.key]
			if !ok {
				return nil, false
			}
		case []any:
			if p.idx < 0 || p.idx >= len(c) {
				return nil, false
			}
			cur = c[p.idx]
		default:
			return nil, false
		}
	}
	return cur, true
}

type pathPart struct {
	key string
	idx int
}

func splitPath(path string) []pathPart {
	var out []pathPart
	buf := ""
	for i := 0; i < len(path); i++ {
		c := path[i]
		switch c {
		case '.':
			if buf != "" {
				out = append(out, pathPart{key: buf, idx: -1})
				buf = ""
			}
		case '[':
			if buf != "" {
				out = append(out, pathPart{key: buf, idx: -1})
				buf = ""
			}
			j := strings.IndexByte(path[i:], ']')
			if j < 0 {
				return out
			}
			idx, _ := strconv.Atoi(path[i+1 : i+j])
			out = append(out, pathPart{idx: idx})
			i += j
		default:
			buf += string(c)
		}
	}
	if buf != "" {
		out = append(out, pathPart{key: buf, idx: -1})
	}
	return out
}

func AsFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func AsString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func Truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0 && !math.IsNaN(x)
	case nil:
		return false
	default:
		return !reflect.ValueOf(v).IsZero()
	}
}

func EqualJSON(a, b any) bool {
	af, aok := AsFloat(a)
	bf, bok := AsFloat(b)
	if aok && bok {
		return math.Abs(af-bf) < 1e-9
	}
	return reflect.DeepEqual(a, b)
}

func Trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func CanonicalString(v any) string { return MustJSON(v) }
