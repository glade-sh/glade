package sema

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestConstructorAssignsUninitializedPrivateInheritedInteger(t *testing.T) {
	files := map[string]string{
		"Container": `public class Container {
			public virtual class Base {
				private final Integer value;
				public Integer read() { return value; }
			}
			public class Child extends Base {
				public Child() { value = 7; }
			}
			public Integer observe() { return new Child().read(); }
		}`,
	}
	for major := 50; major <= 61; major++ {
		api := strconv.Itoa(major) + ".0"
		t.Run(api, func(t *testing.T) {
			result := analyzeClassAPIVersions(t, api, files, nil)
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					t.Errorf("native constructor executes at API %s: %s", api, d.Message)
				}
			}
		})
	}
}
