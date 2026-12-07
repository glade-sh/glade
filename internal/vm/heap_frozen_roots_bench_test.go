package vm

import (
	"fmt"
	"testing"
)

func BenchmarkHeapFrozenStaticRoots(b *testing.B) {
	for _, classes := range []int{50, 1000} {
		b.Run(fmt.Sprintf("classes=%d", classes), func(b *testing.B) {
			base := strictHeapBenchMachine(b, 10, 2)
			for i := 10; i < classes; i++ {
				if err := base.RegisterClass(Class{Name: fmt.Sprintf("HeapClass%d", i)}); err != nil {
					b.Fatal(err)
				}
			}
			base.FreezeClassLookup()
			program, err := CompileAnonymous("Integer size = Limits.getHeapSize();")
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				machine := base.CloneRuntimeFrozenShared(nil)
				machine.SetLimitMode(LimitModeStrict)
				if _, err := machine.Execute(program); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
