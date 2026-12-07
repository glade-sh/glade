package apextest

import (
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// legacyRuntimePatchStaticReferenceFingerprint is the regular expression
// implementation the byte scanner replaced. The fingerprint text must not
// change: it is compared with values retained from earlier requests.
func legacyRuntimePatchStaticReferenceFingerprint(source string) string {
	pattern := legacyRuntimePatchReferencePattern
	withoutComments := runtimePatchStripComments(source)
	references := pattern.FindAllString(withoutComments, -1)
	for i := range references {
		references[i] = strings.Join(strings.Fields(references[i]), "")
	}
	return strings.Join(references, "\x00") + "\x01" + strings.Join(runtimePatchStringLiterals(withoutComments), "\x00")
}

var legacyRuntimePatchReferencePattern = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

func checkRuntimePatchReferenceFingerprint(t *testing.T, source string) {
	t.Helper()
	if got, want := runtimePatchStaticReferenceFingerprint(source), legacyRuntimePatchStaticReferenceFingerprint(source); got != want {
		t.Fatalf("static reference fingerprint changed for %q:\n got %q\nwant %q", source, got, want)
	}
}

func TestRuntimePatchStaticReferenceFingerprintMatchesLegacy(t *testing.T) {
	for _, source := range []string{
		"",
		" ",
		"a",
		"_",
		"9",
		"9abc 12 a9b _9 __x__ A_Z0",
		"public class A { Integer x = 1; }",
		"x='it''s' + \"two\" + 'a\\'b';",
		"a // comment b\nc /* d\n e */ f",
		"'unterminated",
		"/* unterminated",
		"caf\u00e9 na\u00efve \u212aelvin \u017ftring x\u00e9y",
		"\xff\xfea\x80b\xc3",
		"@[`{ A@Z[ a`z{ 0/9: _",
		"a.b(c)[d]<e>,f;g:h?i!j",
	} {
		checkRuntimePatchReferenceFingerprint(t, source)
	}
	tokens := []string{"a", "Z", "_", "9", "0", "abc", "Account", " ", "\n", "\t", ".", "(", ")", ";", "'", "\"", "\\", "//", "/*", "*/", "@", "[", "`", "{", "\u00e9", "\x80", "\xff"}
	random := rand.New(rand.NewSource(20261130))
	var source strings.Builder
	for range 20000 {
		source.Reset()
		for range random.Intn(20) {
			source.WriteString(tokens[random.Intn(len(tokens))])
		}
		checkRuntimePatchReferenceFingerprint(t, source.String())
	}
}

func TestRuntimePatchStaticReferenceFingerprintMatchesLegacyOnFixtures(t *testing.T) {
	files := 0
	err := filepath.WalkDir("testdata", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !(strings.HasSuffix(path, ".cls") || strings.HasSuffix(path, ".trigger")) {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		checkRuntimePatchReferenceFingerprint(t, string(content))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("no Apex fixtures found")
	}
}

func TestRuntimePatchStaticReferenceFingerprintRetainsCompactResults(t *testing.T) {
	const count = 64
	source := "class Spacious {" + strings.Repeat(" ", 512<<10) + "}"
	const want = "class\x00Spacious\x01"
	var fingerprints [count]string
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for i := range fingerprints {
		fingerprints[i] = runtimePatchStaticReferenceFingerprint(source)
		if fingerprints[i] != want {
			t.Fatalf("fingerprint = %q, want %q", fingerprints[i], want)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(source)
	runtime.KeepAlive(fingerprints)

	// Allow for unrelated heap activity while detecting source-sized
	// allocations retained by these 15-byte fingerprints.
	const allowance = 4 << 20
	retained := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if retained > allowance {
		t.Fatalf("%d fingerprints retained %d additional heap bytes, want at most %d", count, retained, allowance)
	}
	t.Logf("%d fingerprints changed live heap by %d bytes", count, retained)
}

func BenchmarkRuntimePatchStaticReferenceFingerprint(b *testing.B) {
	var source strings.Builder
	source.WriteString("public class BenchService {\n")
	for step := range 12 {
		source.WriteString("    public static Integer add")
		source.WriteString(strings.Repeat("x", step%3))
		source.WriteString("(Integer value) { return value + 1; } // note\n")
		source.WriteString("    public static String label() { return 'bench service step provides a digest body of realistic size'; }\n")
	}
	source.WriteString("}\n")
	text := source.String()
	b.ReportAllocs()
	for b.Loop() {
		runtimePatchStaticReferenceFingerprint(text)
	}
}
