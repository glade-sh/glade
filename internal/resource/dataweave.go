package resource

import (
	"fmt"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func loadDataWeaveResources(p project.Project) ([]storage.DataWeaveResourceMetadata, error) {
	sources, err := p.DataWeaveSources()
	if err != nil {
		return nil, err
	}
	out := make([]storage.DataWeaveResourceMetadata, 0, len(sources))
	for _, script := range sources {
		var content string
		if script.ContentPath != "" {
			data, err := p.ReadFile(script.ContentPath)
			if err != nil {
				return nil, fmt.Errorf("load DataWeave source %s: %w", script.ContentPath, err)
			}
			content = string(data)
		}
		out = append(out, storage.DataWeaveResourceMetadata{
			Name: script.Name, Namespace: script.Namespace, APIVersion: script.APIVersion,
			IsGlobal: script.IsGlobal, ContentPath: script.ContentPath, MetadataPath: script.MetadataPath,
			Content: content,
		})
	}
	return out, nil
}
