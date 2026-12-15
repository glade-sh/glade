package project_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/slacklocal"
)

func BenchmarkAuditSelectedApexFiles(b *testing.B) {
	for _, tc := range []struct {
		roots        int
		filesPerRoot int
	}{
		{roots: 0, filesPerRoot: 240},
		{roots: 1, filesPerRoot: 240},
		{roots: 12, filesPerRoot: 20},
		{roots: 80, filesPerRoot: 20},
	} {
		b.Run(fmt.Sprintf("roots-%d", tc.roots), func(b *testing.B) {
			p := project.Project{Root: b.TempDir(), SourceNamespaceRoots: map[string]string{}}
			for i := 0; i < max(tc.roots, 1); i++ {
				dir := filepath.Join(p.Root, fmt.Sprintf("package-%03d", i))
				if i < tc.roots {
					p.SourceNamespaceRoots[dir] = fmt.Sprintf("ns%d", i)
				}
				for j := 0; j < tc.filesPerRoot; j++ {
					p.ApexFiles = append(p.ApexFiles, filepath.Join(dir, "classes", fmt.Sprintf("Class_%03d_%03d.cls", i, j)))
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if selected := p.SelectedApexFiles(); len(selected) != len(p.ApexFiles) {
					b.Fatalf("selected %d sources, want %d", len(selected), len(p.ApexFiles))
				}
			}
		})
	}
}

func BenchmarkAuditLoadNestedProject(b *testing.B) {
	for _, tc := range []struct {
		roots        int
		filesPerRoot int
	}{
		{roots: 0, filesPerRoot: 240},
		{roots: 1, filesPerRoot: 240},
		{roots: 12, filesPerRoot: 20},
		{roots: 80, filesPerRoot: 20},
	} {
		b.Run(fmt.Sprintf("roots-%d", tc.roots), func(b *testing.B) {
			root := b.TempDir()
			auditWriteSource(b, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			for i := 0; i < max(tc.roots, 1); i++ {
				dir := filepath.Join(root, "force-app", fmt.Sprintf("package-%03d", i))
				if i < tc.roots {
					auditWriteSource(b, filepath.Join(dir, "sfdx-project.json"), fmt.Sprintf(`{"namespace":"ns%d"}`, i))
				}
				for j := 0; j < tc.filesPerRoot; j++ {
					name := fmt.Sprintf("Class_%03d_%03d", i, j)
					auditWriteSource(b, filepath.Join(dir, "classes", name+".cls"), "public class "+name+" {}")
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				p, err := project.Load(root)
				if err != nil || len(p.ApexFiles) != tc.filesPerRoot*max(tc.roots, 1) || len(p.SourceNamespaceRoots) != tc.roots {
					b.Fatalf("load returned %d sources and %d namespace roots, err %v", len(p.ApexFiles), len(p.SourceNamespaceRoots), err)
				}
			}
		})
	}
}

func auditWriteSource(b *testing.B, path, contents string) {
	b.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		b.Fatal(err)
	}
}

func BenchmarkMetadataNamespaceResolution(b *testing.B) {
	p := project.Project{Root: b.TempDir(), SourceNamespaceRoots: map[string]string{}}
	for i := range 64 {
		ns := fmt.Sprintf("ns%d", i)
		dir := filepath.Join(p.Root, ns)
		p.SourceNamespaceRoots[dir] = ns
		app := filepath.Join(dir, "slackapps", "Fixture.slackapp")
		view := filepath.Join(dir, "viewdefinitions", "Fixture.view")
		script := filepath.Join(dir, "dw", "Fixture.dwl")
		auditWriteSource(b, app, "description: Fixture")
		auditWriteSource(b, view, "components: []")
		auditWriteSource(b, script+"-meta.xml", "<DataWeaveResource/>")
		p.SlackAppFiles = append(p.SlackAppFiles, app)
		p.SlackViewFiles = append(p.SlackViewFiles, view)
		p.DataWeaveFiles = append(p.DataWeaveFiles, script)
		p.DataWeaveMetas = append(p.DataWeaveMetas, script+"-meta.xml")
	}
	b.Run("DataWeave", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if scripts, err := p.DataWeaveSources(); err != nil || len(scripts) != len(p.DataWeaveFiles) {
				b.Fatalf("loaded %d scripts: %v", len(scripts), err)
			}
		}
	})
	b.Run("Slack", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := slacklocal.Load(p); err != nil {
				b.Fatal(err)
			}
		}
	})
}
