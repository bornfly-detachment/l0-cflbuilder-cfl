package cfl

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"sort"
	"strings"
	"time"
)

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
	if err := enc.Encode(sanitizeJSON(out)); err != nil {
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

func ExitCode(verdict string) int {
	switch verdict {
	case "pass", "warn":
		return 0
	case "n/a", "needs-human":
		return 2
	case "fail":
		return 1
	default:
		return 1
	}
}

func latencyMs(start time.Time) int64 { return time.Since(start).Milliseconds() }

func defaultStr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func clampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func round6(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	return math.Round(x*1_000_000) / 1_000_000
}

func sha256Ref(v any) string {
	h := sha256.Sum256(canonicalBytes(v))
	return "sha256:" + hex.EncodeToString(h[:])
}

func canonicalBytes(v any) []byte {
	b, _ := json.Marshal(sanitizeJSON(v))
	return b
}

func sanitizeJSON(v any) any { return sanitizeValue(reflect.ValueOf(v)) }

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
				if name == "-" || name == "" {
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

func sortedStrings(xs []string) []string {
	out := append([]string(nil), xs...)
	sort.Strings(out)
	return out
}

func stringSet(xs []string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func asStringSlice(v any) []string {
	switch xs := v.(type) {
	case []string:
		return append([]string(nil), xs...)
	case []any:
		out := []string{}
		for _, x := range xs {
			out = append(out, fmt.Sprint(x))
		}
		return out
	case string:
		if xs == "" {
			return nil
		}
		return []string{xs}
	default:
		return nil
	}
}

func asFloat(v any) (float64, bool) {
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
	default:
		return 0, false
	}
}

func getPath(m map[string]any, path string) (any, bool) {
	cur := any(m)
	for _, part := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = mm[part]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}
