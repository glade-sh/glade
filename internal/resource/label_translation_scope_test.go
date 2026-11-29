package resource

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func rawPtr(s string) *string { return &s }

func TestCapturedTranslationValue(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{" \t\r\n", ""},
		{"　      ", ""},
		{"  text  ", "  text  "},
		{" ", " "},
		{" ", " "},
	} {
		if got := capturedTranslationValue(tc.in); got != tc.want {
			t.Errorf("capturedTranslationValue(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLabelFileSuffixes(t *testing.T) {
	for path, want := range map[string]bool{"a.translation": true, "A.Translation-Meta.XML": true, "a.labels": false, "": false} {
		if got := labelTranslationFile(path); got != want {
			t.Errorf("labelTranslationFile(%q) = %v", path, got)
		}
	}
	for path, want := range map[string]bool{"a.labels": true, "A.LABELS-META.XML": true, "a.translation": false, "": false} {
		if got := labelMasterFile(path); got != want {
			t.Errorf("labelMasterFile(%q) = %v", path, got)
		}
	}
}

func TestLocalLabelTranslationScope(t *testing.T) {
	master := storage.LabelMetadata{Name: "Greeting", Value: "Hello", File: "x/CustomLabels.labels-meta.xml"}
	other := storage.LabelMetadata{Name: "Other", Value: "Other", File: "x/CustomLabels.labels-meta.xml"}

	t.Run("no translation source", func(t *testing.T) {
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{master}}
		got, value, ok := LocalLabelTranslationScope(registry, "", "Greeting")
		if ok || value != "" || len(got.Labels) != 1 {
			t.Fatalf("got %v %q %v", got.Labels, value, ok)
		}
	})

	t.Run("translation without master", func(t *testing.T) {
		translation := storage.LabelMetadata{Name: "Greeting", Value: "Hola", File: "t/es.translation", TranslationSourceRaw: rawPtr("Hola")}
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{translation}}
		if _, _, ok := LocalLabelTranslationScope(registry, "", "Greeting"); ok {
			t.Fatal("translation without a master label must not be scoped")
		}
	})

	t.Run("normalized value matches source", func(t *testing.T) {
		translation := storage.LabelMetadata{Name: "Greeting", Value: "Hola", File: "t/es.translation", TranslationSourceRaw: rawPtr("Hola")}
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{master, translation}}
		if _, _, ok := LocalLabelTranslationScope(registry, "", "Greeting"); ok {
			t.Fatal("an unchanged translation is not affected")
		}
	})

	t.Run("differing source text replaces value", func(t *testing.T) {
		translation := storage.LabelMetadata{Name: "Greeting", Value: "Hola", File: "t/es.translation", TranslationSourceRaw: rawPtr(" Hola ")}
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{master, translation, other}}
		got, value, ok := LocalLabelTranslationScope(registry, "", " greeting ")
		if !ok || value != "Hello" {
			t.Fatalf("ok=%v value=%q", ok, value)
		}
		if len(got.Labels) != 2 {
			t.Fatalf("labels = %+v", got.Labels)
		}
		if got.Labels[1].Value != " Hola " {
			t.Fatalf("translation value = %q", got.Labels[1].Value)
		}
	})

	t.Run("blank source drops translation in the default namespace", func(t *testing.T) {
		translation := storage.LabelMetadata{Name: "Greeting", Value: "", File: "t/es.translation-meta.xml", TranslationSourceRaw: rawPtr("  ")}
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{master, translation}}
		got, value, ok := LocalLabelTranslationScope(registry, "", "Greeting")
		if !ok || value != "Hello" || len(got.Labels) != 1 || got.Labels[0].File != master.File {
			t.Fatalf("got %+v %q %v", got.Labels, value, ok)
		}
	})

	t.Run("namespace mismatch", func(t *testing.T) {
		translation := storage.LabelMetadata{Name: "Greeting", Namespace: "ns", File: "t/es.translation", TranslationSourceRaw: rawPtr("x")}
		registry := storage.MetadataRegistry{Labels: []storage.LabelMetadata{master, translation}}
		if _, _, ok := LocalLabelTranslationScope(registry, "", "Greeting"); ok {
			t.Fatal("namespaced translation must not match the default namespace")
		}
	})
}
