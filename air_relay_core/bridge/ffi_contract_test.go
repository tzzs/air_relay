package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// This test is the executable contract between the Go C-ABI surface and the
// Dart FFI layer. It replaces the hand-maintained C-ABI table that used to
// live in CLAUDE.md and had already drifted from the source.
//
// Invariants:
//  1. every //export symbol in bridge.go has a DynamicLibrary.lookup in
//     core_bindings_ffi.dart (and vice versa);
//  2. every exported symbol has a method on the stub binding used by tests;
//  3. the number of *C.char parameters matches the Dart Pointer<Utf8> arity;
//  4. the EventType constants agree between Go and Dart.

// dartMethodAliases lists exported symbols whose stub method is deliberately
// named differently from the lower-camel-case form of the symbol.
var dartMethodAliases = map[string]string{
	"SetCallbackFunction": "setEventCallback",
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test file path")
	}
	// .../air_relay_core/bridge/ffi_contract_test.go -> repo root
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func readRepoFile(t *testing.T, root string, parts ...string) string {
	t.Helper()
	path := filepath.Join(append([]string{root}, parts...)...)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func sortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func setDiff(a, b map[string]struct{}) []string {
	var out []string
	for k := range a {
		if _, ok := b[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

var (
	reExport         = regexp.MustCompile(`(?m)^//export\s+(\w+)`)
	reGoFunc         = regexp.MustCompile(`(?s)func\s+(\w+)\s*\(([^)]*)\)`)
	reDartLookup     = regexp.MustCompile(`lookup<NativeFunction<(\w+)>>\('([^']+)'\)`)
	reDartTypedef    = regexp.MustCompile(`(?s)typedef\s+(\w+)\s*=\s*(.*?);`)
	reStubMethod     = regexp.MustCompile(`(?m)^\s+(?:int|void|String|bool)\s+(\w+)\s*\(`)
	reGoEventConst   = regexp.MustCompile(`(?m)^\s*(Event\w+)\s*(?:= iota)?\s*$`)
	reDartEventConst = regexp.MustCompile(`static\s+const\s+int\s+(\w+)\s*=\s*(\d+)\s*;`)
)

func goExports(src string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, m := range reExport.FindAllStringSubmatch(src, -1) {
		out[m[1]] = struct{}{}
	}
	return out
}

func goArity(src string) map[string]int {
	out := map[string]int{}
	for _, m := range reGoFunc.FindAllStringSubmatch(src, -1) {
		out[m[1]] = strings.Count(m[2], "*C.char")
	}
	return out
}

func dartLookups(src string) (symbols map[string]struct{}, typedefs map[string]string) {
	symbols = map[string]struct{}{}
	typedefs = map[string]string{}
	for _, m := range reDartLookup.FindAllStringSubmatch(src, -1) {
		typedefs[m[2]] = m[1]
		symbols[m[2]] = struct{}{}
	}
	return symbols, typedefs
}

// dartArity counts only the parameters of a typedef, not its return type.
// e.g. `Pointer<Utf8> Function(Pointer<Utf8>)` has arity 1, not 2.
func dartArity(src string, typedefName string) (int, bool) {
	for _, m := range reDartTypedef.FindAllStringSubmatch(src, -1) {
		if m[1] != typedefName {
			continue
		}
		body := m[2]
		idx := strings.Index(body, "Function(")
		if idx < 0 {
			return 0, true
		}
		params := body[idx+len("Function("):]
		if end := strings.LastIndex(params, ")"); end >= 0 {
			params = params[:end]
		}
		return strings.Count(params, "Pointer<Utf8>"), true
	}
	return 0, false
}

func TestFFIExportsMatchDartBindings(t *testing.T) {
	root := repoRoot(t)
	goSrc := readRepoFile(t, root, "air_relay_core", "bridge", "bridge.go")
	dartSrc := readRepoFile(t, root, "air_relay_app", "lib", "ffi", "core_bindings_ffi.dart")

	exports := goExports(goSrc)
	lookups, typedefs := dartLookups(dartSrc)

	if len(exports) == 0 {
		t.Fatal("parsed zero //export symbols from bridge.go; parser or file layout changed")
	}

	if missing := setDiff(exports, lookups); len(missing) > 0 {
		t.Errorf("Go exports with no Dart FFI lookup: %v", missing)
	}
	if orphan := setDiff(lookups, exports); len(orphan) > 0 {
		t.Errorf("Dart FFI lookups with no matching Go export (will fail at runtime): %v", orphan)
	}

	arity := goArity(goSrc)
	for name := range exports {
		if _, ok := arity[name]; !ok {
			t.Errorf("could not parse Go signature for exported symbol %q", name)
			continue
		}
		typedefName, ok := typedefs[name]
		if !ok {
			continue // already reported as missing lookup
		}
		dartArgs, found := dartArity(dartSrc, typedefName)
		if !found {
			t.Errorf("missing Dart typedef %q for export %q", typedefName, name)
			continue
		}
		if dartArgs != arity[name] {
			t.Errorf("arity mismatch for %s: Go takes %d *C.char, Dart %s takes %d Pointer<Utf8>",
				name, arity[name], typedefName, dartArgs)
		}
	}
}

func TestEveryExportHasStubMethod(t *testing.T) {
	root := repoRoot(t)
	goSrc := readRepoFile(t, root, "air_relay_core", "bridge", "bridge.go")
	stubSrc := readRepoFile(t, root, "air_relay_app", "lib", "ffi", "core_bindings_stub.dart")

	methods := map[string]struct{}{}
	for _, m := range reStubMethod.FindAllStringSubmatch(stubSrc, -1) {
		methods[m[1]] = struct{}{}
	}

	for name := range goExports(goSrc) {
		want := dartMethodAliases[name]
		if want == "" {
			if name == "" {
				continue
			}
			want = strings.ToLower(name[:1]) + name[1:]
		}
		if _, ok := methods[want]; !ok {
			t.Errorf("export %q has no stub method %q in core_bindings_stub.dart", name, want)
		}
	}
}

func TestEventTypeConstantsMatch(t *testing.T) {
	root := repoRoot(t)
	goSrc := readRepoFile(t, root, "air_relay_core", "bridge", "bridge.go")
	dartSrc := readRepoFile(t, root, "air_relay_app", "lib", "ffi", "core_bindings_ffi.dart")

	var goNames []string
	inBlock := false
	for _, line := range strings.Split(goSrc, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "const (") {
			inBlock = true
			continue
		}
		if inBlock && trimmed == ")" {
			inBlock = false
			continue
		}
		if !inBlock {
			continue
		}
		if m := reGoEventConst.FindStringSubmatch(trimmed); m != nil {
			goNames = append(goNames, m[1])
		}
	}

	type dartConst struct {
		name string
		val  int
	}
	var dartConsts []dartConst
	for _, m := range reDartEventConst.FindAllStringSubmatch(dartSrc, -1) {
		var v int
		fmt.Sscanf(m[2], "%d", &v)
		dartConsts = append(dartConsts, dartConst{m[1], v})
	}

	if len(goNames) == 0 || len(dartConsts) == 0 {
		t.Fatalf("could not parse event constants (go=%d, dart=%d)", len(goNames), len(dartConsts))
	}
	if len(goNames) != len(dartConsts) {
		t.Fatalf("event constant count mismatch: Go has %d, Dart has %d", len(goNames), len(dartConsts))
	}
	for i, c := range dartConsts {
		if c.val != i {
			t.Errorf("Dart event constant %q = %d, expected iota value %d", c.name, c.val, i)
		}
	}
}
