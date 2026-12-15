package typesys

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
)

const dataWeaveScriptResourceOwner = "DataWeaveScriptResource"

// IsDataWeaveScriptResource reports whether the type was generated from a
// project's DataWeave resource metadata or script file.
func (s TypeSymbol) IsDataWeaveScriptResource() bool {
	if s.Kind != apexast.DeclarationClass || s.OwnerName != dataWeaveScriptResourceOwner ||
		s.SuperClass != "DataWeave.Script" || !strings.HasPrefix(s.Name, dataWeaveScriptResourceOwner+".") {
		return false
	}
	file := strings.ToLower(s.File)
	return strings.HasSuffix(file, ".dwl") || strings.HasSuffix(file, ".dwl-meta.xml")
}

func appendDataWeaveScriptResourceSymbols(idx *Index, p project.Project, dependency bool, version string) {
	scripts, err := p.DataWeaveSources()
	if err != nil {
		idx.Diagnostics = append(idx.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADEDATAWEAVE001",
			Message:  err.Error(),
		})
		return
	}
	for _, script := range scripts {
		if script.Name == "" {
			continue
		}
		file := script.ContentPath
		if file == "" {
			file = script.MetadataPath
		}
		visibility := "public"
		if script.IsGlobal {
			visibility = "global"
		}
		idx.Types = append(idx.Types, TypeSymbol{
			Kind:                apexast.DeclarationClass,
			Name:                dataWeaveScriptResourceOwner + "." + script.Name,
			OwnerName:           dataWeaveScriptResourceOwner,
			LocalName:           script.Name,
			NestingDepth:        1,
			File:                file,
			Namespace:           script.Namespace,
			SourceRoot:          p.Root,
			Dependency:          dependency,
			Version:             version,
			EffectiveAPIVersion: script.APIVersion,
			SuperClass:          "DataWeave.Script",
			Modifiers:           []string{visibility},
			Members: []MemberSymbol{
				{
					Kind:      apexast.DeclarationConstructor,
					Name:      script.Name,
					Modifiers: []string{visibility},
				},
				{
					Kind:      apexast.DeclarationMethod,
					Name:      "execute",
					Type:      "DataWeave.Result",
					Modifiers: []string{visibility, "passive-generated"},
					Parameters: []apexast.Parameter{{
						Name: "inputs",
						Type: "Map<String,Object>",
					}},
				},
			},
		})
	}
}

func dataWeaveSymbolInputs(p project.Project) map[string]string {
	if len(p.DataWeaveFiles)+len(p.DataWeaveMetas) == 0 {
		return nil
	}
	inputs := make(map[string]string, len(p.DataWeaveFiles)+len(p.DataWeaveMetas))
	for _, path := range p.DataWeaveFiles {
		// The generated Apex class depends on the script's name, not its body.
		inputs[path] = ""
	}
	for _, path := range p.DataWeaveMetas {
		data, err := p.ReadFile(path)
		if err != nil {
			inputs[path] = "unreadable"
			continue
		}
		inputs[path] = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	return inputs
}
