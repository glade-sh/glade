package project

import (
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The original resolver scanned every root and kept the longest cleaned
// matching spelling. Equally long spellings could win in either map order.
func scannedSourceNamespaces(roots map[string]string, path, fallback string) []string {
	path = filepath.Clean(path)
	bestLen := 0
	matches := []string{fallback}
	for root, ns := range roots {
		root = filepath.Clean(root)
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			continue
		}
		if len(root) > bestLen {
			bestLen = len(root)
			matches = matches[:0]
		}
		if len(root) == bestLen {
			matches = append(matches, ns)
		}
	}
	return matches
}

func TestSourceNamespaceResolutionEquivalence(t *testing.T) {
	check := func(t *testing.T, roots map[string]string, paths []string) {
		t.Helper()
		p := Project{SourceNamespaceRoots: roots}
		batch := p.SourceNamespaceResolver()
		for _, path := range paths {
			for _, fallback := range []string{"fallback", ""} {
				want := scannedSourceNamespaces(roots, path, fallback)
				if got := batch(path, fallback); !slices.Contains(want, got) {
					t.Fatalf("batch lookup of %q with fallback %q returned %q, want one of %q", path, fallback, got, want)
				}
				if got := p.SourceNamespaceForFile(path, fallback); !slices.Contains(want, got) {
					t.Fatalf("single-file lookup of %q with fallback %q returned %q, want one of %q", path, fallback, got, want)
				}
			}
		}
	}

	t.Run("path spellings", func(t *testing.T) {
		sep := string(filepath.Separator)
		roots := map[string]string{
			"":                             "current",
			"..":                           "parent",
			"pkg":                          "outer",
			"pkg" + sep + ".":              "tie",
			filepath.Join("pkg", "nested"): "",
			filepath.Join("pkg", "A.cls"):  "exact",
			"KK":                           "folded",
			filepath.Join("KK", "X"):       "deep",
			`pkg\back`:                     "backslash",
		}
		paths := []string{
			"", ".", "..", filepath.Join("..", "A.cls"), filepath.Join("..", "..", "A.cls"),
			"pkg", "pkg/A.cls", "pkg/Nested/A.cls", "pkg/nested/A.cls", "pkg-other/A.cls",
			"pkg//discard/../nested/./A.cls", "KK/X/A.cls", `pkg\back\A.cls`, `pkg\back/A.cls`,
		}
		if runtime.GOOS == "windows" {
			roots[`\\host\share`] = "share"
			roots[`C:\pkg`] = "drive"
			paths = append(paths, `\\HOST\SHARE\A.cls`, `c:/pkg/A.cls`, `D:\pkg\A.cls`)
		}
		check(t, nil, paths)
		check(t, roots, paths)
	})

	t.Run("random trees", func(t *testing.T) {
		base := t.TempDir()
		for trial := range 30 {
			t.Run(strconv.Itoa(trial), func(t *testing.T) {
				rng := rand.New(rand.NewSource(int64(trial)))
				dirs := []string{base}
				roots := map[string]string{}
				paths := []string{filepath.Join(base, "outside", "A.cls")}
				for i := range 48 {
					parent := dirs[rng.Intn(len(dirs))]
					dir := filepath.Join(parent, "pkg"+strconv.Itoa(rng.Intn(16)))
					dirs = append(dirs, dir)
					if rng.Intn(2) == 0 {
						ns := ""
						if rng.Intn(3) != 0 {
							ns = strconv.Itoa(i)
						}
						roots[dir] = ns
					}
					paths = append(paths, dir, filepath.Join(dir, "classes", "A.cls"))
				}
				check(t, roots, paths)
			})
		}
	})

	if runtime.GOOS != "windows" {
		t.Run("lexical symlink ownership", func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "target")
			alias := filepath.Join(root, "alias")
			if err := os.Mkdir(target, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(target, "A.cls"), nil, 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, alias); err != nil {
				t.Fatal(err)
			}
			check(t, map[string]string{target: "target", alias: "alias"},
				[]string{filepath.Join(target, "A.cls"), filepath.Join(alias, "A.cls")})
		})
	}
	t.Run("selection allocations with unclean aliases", func(t *testing.T) {
		checkSelectedApexFilesNamespaceIndexAllocations(t, func(packages, name string) string {
			// Keep a literal dot component that filepath.Join would clean.
			return packages + string(filepath.Separator) + "." + string(filepath.Separator) + name
		})
	})
}

func TestApexSourceNamespaceFoldedTies(t *testing.T) {
	// Vary the index construction order. A longer cleaned spelling supersedes
	// all of the shorter aliases, even when those aliases had tied.
	p := Project{SourceNamespaceRoots: map[string]string{
		"KK": "short upper", "kk": "short lower", "KK": "long",
		filepath.Join("KK", "X"): "child",
		"pkg":                    "", "PKG": "pkg",
	}}
	for range 64 {
		resolve := p.sourceNamespaceResolver(true)
		if got := resolve(filepath.Join("kk", "x", "A.cls"), "fallback"); got != "long" {
			t.Fatalf("folded ancestor with longest spelling resolved to %q, want long", got)
		}
		if got := resolve(filepath.Join("Pkg", "A.cls"), "fallback"); got != "" && got != "pkg" {
			t.Fatalf("equal-length roots resolved to %q, want empty or pkg", got)
		}
	}
	t.Run("selection allocations with case variants", func(t *testing.T) {
		checkSelectedApexFilesNamespaceIndexAllocations(t, func(packages, name string) string {
			return filepath.Join(packages, strings.ToLower(name))
		})
	})
}

func checkSelectedApexFilesNamespaceIndexAllocations(t *testing.T, aliasPath func(packages, name string) string) {
	t.Helper()
	root := t.TempDir()
	packages := filepath.Join(root, "packages")
	project := Project{Root: root, PackageDirectories: []PackageDirectory{
		{Path: "packages/Pkg0"}, {Path: "packages/Pkg1"}, {Path: "plain"},
	}}
	var files []string
	for i := range 32 {
		files = append(files, filepath.Join(packages, "Pkg0", "Class"+strconv.Itoa(i)+".cls"))
	}
	// Pkg1 wins over Pkg0 for Class0, while its unpackaged copy stays visible.
	files = append(files, filepath.Join(packages, "Pkg1", "Class0.cls"), filepath.Join(root, "plain", "Class0.cls"))

	allocs := func(t *testing.T, files, want []string, roots map[string]string) float64 {
		t.Helper()
		p := project
		p.ApexFiles, p.SourceNamespaceRoots = files, roots
		return testing.AllocsPerRun(5, func() {
			if got := p.SelectedApexFiles(); !slices.Equal(got, want) {
				t.Fatalf("selected %q, want %q", got, want)
			}
		})
	}
	// Indexing the roots once and selecting the files should cost at most a
	// small multiple of those same operations measured separately.
	fileAllocs := allocs(t, files, files[1:], map[string]string{packages: "ns"})
	roots := map[string]string{}
	for i := range 2048 {
		name := "Pkg" + strconv.Itoa(i)
		roots[filepath.Join(packages, name)] = "ns"
		roots[aliasPath(packages, name)] = "alias"
	}
	indexAllocs := allocs(t, files[:1], files[:1], roots)
	got := allocs(t, files, files[1:], roots)
	if got > 2*(fileAllocs+indexAllocs) {
		t.Fatalf("selection allocated %.0f times (all files with one root: %.0f, one file with all roots: %.0f)", got, fileAllocs, indexAllocs)
	}
}
