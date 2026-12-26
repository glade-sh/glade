package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type canvasShape struct {
	name, field, fill, paint, check string
}

func canvasShapes() []canvasShape {
	var shapes []canvasShape
	for _, element := range []string{"Integer", "Object", "String", "Decimal"} {
		initial, ink, expected := "0", "i + 1", "at + 1"
		if element == "String" {
			initial, ink, expected = "''", "String.valueOf(i + 1)", "String.valueOf(at + 1)"
		}
		for _, storage := range []string{"Instance", "Static"} {
			field := "List<" + element + "> pixels = new List<" + element + ">();"
			if storage == "Static" {
				field = "static " + field
			}
			shapes = append(shapes, canvasShape{
				storage + element, field, canvasLoop("pixels.add(" + initial + ");"),
				canvasLoop("pixels[i] = " + ink + ";"),
				"System.assertEquals(" + expected + ", pixels[at]);",
			})
		}
	}
	shapes = append(shapes,
		canvasShape{"InstanceMap", "Map<Integer,Integer> pixels = new Map<Integer,Integer>();",
			canvasLoop("pixels.put(i, 0);"), canvasLoop("pixels.put(i, i + 1);"),
			"System.assertEquals(at + 1, pixels.get(at));"},
		canvasShape{"InstanceSet", "Set<Integer> pixels = new Set<Integer>();",
			canvasLoop("pixels.add(i);"), canvasLoop("System.assertEquals(false, pixels.add(i));"),
			"System.assert(pixels.contains(at));"},
		canvasShape{"InstanceRows", "List<List<Integer>> pixels = new List<List<Integer>>();",
			`for (Integer y = 0; y < height; y++) {
				List<Integer> row = new List<Integer>();
				for (Integer x = 0; x < width; x++) { row.add(0); }
				pixels.add(row);
			}`,
			`for (Integer y = 0; y < height; y++) {
				for (Integer x = 0; x < width; x++) { pixels[y][x] = y * width + x + 1; }
			}`,
			`Integer y = at / width;
			  System.assertEquals(width, pixels[y].size());
			  System.assertEquals(at + 1, pixels[y][at - y * width]);`},
	)
	return shapes
}

// Do the first iteration explicitly so a million pixels fit the VM's
// per-loop guard, which also counts the last, false condition evaluation.
func canvasLoop(body string) string {
	return fmt.Sprintf("Integer i = 0; %s\nfor (i = 1; i < width * height; i++) { %s }", body, body)
}

func (s canvasShape) source() string {
	size := "width * height"
	if s.name == "InstanceRows" {
		size = "height"
	}
	// Keep a distinct, unescaped collection alive across every field mutation.
	// An empty escape-tracking set would bypass the writeback walk entirely.
	return fmt.Sprintf(`public class Canvas%[1]s {
		private %[2]s

		public Canvas%[1]s(Integer width, Integer height) {
			List<Integer> live = new List<Integer>{17};
			%[3]s
			System.assertEquals(%[4]s, pixels.size());
			System.assertEquals(17, live[0]);
		}

		public void paint(Integer width, Integer height) {
			List<Integer> live = new List<Integer>{17};
			%[5]s
			System.assertEquals(%[4]s, pixels.size());
			System.assertEquals(17, live[0]);
			for (Integer at : new List<Integer>{0, width * height / 2, width * height - 1}) {
				%[6]s
			}
		}
	}`, s.name, s.field, s.fill, size, s.paint, s.check)
}

func canvasRuntime(tb testing.TB, shapes []canvasShape) *vm.VM {
	tb.Helper()
	root := tb.TempDir()
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	if err := os.MkdirAll(classes, 0755); err != nil {
		tb.Fatal(err)
	}
	const config = `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(config), 0644); err != nil {
		tb.Fatal(err)
	}
	for _, shape := range shapes {
		if err := os.WriteFile(filepath.Join(classes, "Canvas"+shape.name+".cls"), []byte(shape.source()), 0644); err != nil {
			tb.Fatal(err)
		}
	}
	p, err := project.Load(root)
	if err != nil {
		tb.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		tb.Fatal(err)
	}
	index := typesys.Build(p, s)
	for _, diag := range index.Diagnostics {
		if diag.Severity == diagnostic.Error {
			tb.Fatalf("invalid synthetic Apex class: %s", diag.Message)
		}
	}
	template := vm.New(nil)
	if err := apextest.RegisterUncachedProjectRuntimeForRequest(template, index); err != nil {
		tb.Fatal(err)
	}
	return template
}

type canvasTiming struct{ fill, paint time.Duration }

func measureCanvas(tb testing.TB, template *vm.VM, shape canvasShape, n int) canvasTiming {
	tb.Helper()
	const width = 100
	height := n / width
	name := "Canvas" + shape.name
	fill, err := vm.CompileAnonymous(fmt.Sprintf("%s canvas = new %s(%d, %d);", name, name, width, height))
	if err != nil {
		tb.Fatal(err)
	}
	paint, err := vm.CompileAnonymous(fmt.Sprintf("canvas.paint(%d, %d);", width, height))
	if err != nil {
		tb.Fatal(err)
	}
	machine := template.CloneRuntime(nil)
	machine.SetTraceEnabled(false)
	runtime.GC()
	start := time.Now()
	if _, err := machine.Execute(fill); err != nil {
		tb.Fatalf("%s fill at %d pixels: %v", name, n, err)
	}
	filled := time.Now()
	if _, err := machine.Execute(paint); err != nil {
		tb.Fatalf("%s paint at %d pixels: %v", name, n, err)
	}
	return canvasTiming{filled.Sub(start), time.Since(filled)}
}

func TestCanvasFieldScaling(t *testing.T) {
	// The bound is for the product. The check that the package tests run looks at
	// the whole canvas after a change.
	defer vm.SetSharedCollectionVerification(false)()
	shapes := canvasShapes()
	template := canvasRuntime(t, shapes)
	for _, shape := range shapes {
		t.Run(shape.name, func(t *testing.T) {
			var prev canvasTiming
			var prevSize int
			for _, n := range []int{10_000, 100_000, 400_000} {
				elapsed := measureCanvas(t, template, shape, n)
				t.Logf("%d pixels: fill %v, paint %v", n, elapsed.fill, elapsed.paint)
				if prevSize != 0 {
					fillRatio := float64(elapsed.fill) / float64(prev.fill)
					paintRatio := float64(elapsed.paint) / float64(prev.paint)
					// Allow GC and scheduler noise. At these sizes quadratic work
					// would grow by 100x and 16x, respectively.
					bound := 2.5 * float64(n) / float64(prevSize)
					t.Logf("%d to %d: fill %.2fx, paint %.2fx", prevSize, n, fillRatio, paintRatio)
					if fillRatio > bound || paintRatio > bound {
						t.Fatalf("growth exceeded %.1fx from %d to %d pixels", bound, prevSize, n)
					}
				}
				prev, prevSize = elapsed, n
			}
		})
	}
}

func BenchmarkCanvasField(b *testing.B) {
	shapes := canvasShapes()
	template := canvasRuntime(b, shapes)
	for _, shape := range shapes {
		for _, n := range []int{250_000, 500_000, 1_000_000} {
			b.Run(fmt.Sprintf("%s/%d", shape.name, n), func(b *testing.B) {
				var total canvasTiming
				for i := 0; i < b.N; i++ {
					elapsed := measureCanvas(b, template, shape, n)
					total.fill += elapsed.fill
					total.paint += elapsed.paint
				}
				b.ReportMetric(float64(total.fill.Nanoseconds())/float64(b.N), "fill-ns/op")
				b.ReportMetric(float64(total.paint.Nanoseconds())/float64(b.N), "paint-ns/op")
			})
		}
	}
}
