package scripts

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

// Both clients should load the same procedure. In particular, malformed
// frontmatter can silently disable matching by description.
func TestAgentSkillDiscovery(t *testing.T) {
	skills, err := filepath.Glob("../.claude/skills/*/SKILL.md")
	if err != nil || len(skills) == 0 {
		t.Fatalf("discover skills: %v (%d found)", err, len(skills))
	}
	for _, path := range skills {
		dir := filepath.Dir(path)
		name := filepath.Base(dir)
		t.Run(name, func(t *testing.T) {
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			body = bytes.ReplaceAll(body, []byte("\r\n"), []byte("\n"))
			parts := bytes.SplitN(body, []byte("---\n"), 3)
			if len(parts) != 3 || len(parts[0]) != 0 {
				t.Fatal("missing skill frontmatter")
			}
			var meta struct {
				Name, Description string
				ExplicitOnly      bool `yaml:"disable-model-invocation"`
			}
			if err := yaml.Unmarshal(parts[1], &meta); err != nil {
				t.Fatal(err)
			}
			if meta.Name != name || meta.Description == "" {
				t.Fatalf("expected name %q and a description", name)
			}
			link := filepath.Join("..", ".agents", "skills", name)
			target, err := os.Readlink(link)
			if err != nil {
				// Git materializes symlinks as plain text on some checkouts.
				text, err := os.ReadFile(link)
				if err != nil {
					t.Fatal(err)
				}
				target = string(text)
			}
			if filepath.Join(filepath.Dir(link), target) != dir {
				t.Fatalf("skill link points to %q, want %s", target, dir)
			}
			if name == "release-cut" || name == "integration-train" {
				raw, err := os.ReadFile(filepath.Join(dir, "agents", "openai.yaml"))
				if err != nil {
					t.Fatal(err)
				}
				var config struct {
					Policy struct {
						Implicit *bool `yaml:"allow_implicit_invocation"`
					}
				}
				if err := yaml.Unmarshal(raw, &config); err != nil {
					t.Fatal(err)
				}
				if !meta.ExplicitOnly || config.Policy.Implicit == nil || *config.Policy.Implicit {
					t.Fatal("release and train operations must require explicit invocation in both clients")
				}
			}
		})
	}
}
