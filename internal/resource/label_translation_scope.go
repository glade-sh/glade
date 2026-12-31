package resource

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Keep the dependency origin in File across registry saves. An artifact
// path need not end in .json.
const artifactLabelOrigin = "artifact:"

// LabelsForOwner selects the owner before language filtering, even when it has
// no match. With standIns, a source label without a namespace can stand in for
// missing package metadata; a label of another package never does.
func LabelsForOwner(labels []storage.LabelMetadata, owner, name string, standIns bool) []storage.LabelMetadata {
	owned, fallback, packageOwner := ownedLabels(labels, owner, name, standIns)
	// Source projects can supply stand-ins for missing package metadata.
	if len(owned) == 0 && !packageOwner {
		return fallback
	}
	return owned
}

func ownedLabels(labels []storage.LabelMetadata, owner, name string, standIns bool) (owned, fallback []storage.LabelMetadata, packageOwner bool) {
	for _, label := range labels {
		same := strings.EqualFold(label.Namespace, owner)
		if strings.HasPrefix(label.File, artifactLabelOrigin) {
			if !same {
				continue
			}
			packageOwner = true
			if !strings.EqualFold(label.Name, storage.StripNamespaceToken(owner, name)) {
				continue
			}
			owned = append(owned, label)
			continue
		}
		if LabelMatches(label, owner, name) || owner != "" && same && labelNameMatches(label.Name, name) {
			owned = append(owned, label)
		} else if standIns && !same && strings.TrimSpace(label.Namespace) == "" && strings.EqualFold(strings.TrimSpace(label.Name), name) {
			fallback = append(fallback, label)
		}
	}
	return owned, fallback, packageOwner
}

// LocalLabelTranslationScope derives captured local label behavior from
// exact source translation text. Old registries without source text are left
// unchanged. Generic resource lookups retain their existing Value behavior.
func LocalLabelTranslationScope(registry storage.MetadataRegistry, namespace, name string) (storage.MetadataRegistry, string, bool) {
	registry.Labels = LabelsForOwner(registry.Labels, namespace, strings.TrimSpace(name), true)
	for _, translation := range registry.Labels {
		if !strings.EqualFold(translation.Namespace, namespace) || translation.TranslationSourceRaw == nil || !labelTranslationFile(translation.File) || !strings.EqualFold(strings.TrimSpace(translation.Name), strings.TrimSpace(name)) {
			continue
		}
		var master storage.LabelMetadata
		found := false
		for _, label := range registry.Labels {
			if strings.EqualFold(label.Namespace, namespace) && strings.EqualFold(label.Name, translation.Name) && labelMasterFile(label.File) {
				master = label
				found = true
				break
			}
		}
		if !found {
			continue
		}
		affected := false
		for _, label := range registry.Labels {
			if strings.EqualFold(label.Namespace, namespace) && strings.EqualFold(label.Name, translation.Name) && label.TranslationSourceRaw != nil && labelTranslationFile(label.File) {
				value := capturedTranslationValue(*label.TranslationSourceRaw)
				if (namespace == "" && value == "") || (value != "" && value != label.Value) {
					affected = true
					break
				}
			}
		}
		if !affected {
			return registry, "", false
		}
		labels := make([]storage.LabelMetadata, 0, len(registry.Labels))
		for _, label := range registry.Labels {
			if !strings.EqualFold(label.Namespace, namespace) || !strings.EqualFold(strings.TrimSpace(label.Name), strings.TrimSpace(translation.Name)) {
				continue
			}
			if strings.EqualFold(label.Name, translation.Name) && label.TranslationSourceRaw != nil && labelTranslationFile(label.File) {
				value := capturedTranslationValue(*label.TranslationSourceRaw)
				if value == "" {
					if namespace == "" {
						continue
					}
				} else {
					label.Value = value
				}
			}
			labels = append(labels, label)
		}
		registry.Labels = labels
		return registry, master.Value, true
	}
	return registry, "", false
}

func labelTranslationFile(path string) bool {
	path = strings.ToLower(path)
	return strings.HasSuffix(path, ".translation") || strings.HasSuffix(path, ".translation-meta.xml")
}

func labelMasterFile(path string) bool {
	path = strings.ToLower(path)
	return strings.HasSuffix(path, ".labels") || strings.HasSuffix(path, ".labels-meta.xml")
}

// Captures include every XML-valid Unicode White_Space codepoint. Only the
// observed blank codepoints are treated as blank; nonblank text is not trimmed.
func capturedTranslationValue(value string) string {
	for _, r := range value {
		if !(r == '\t' || r == '\n' || r == '\r' || r == ' ' || r == '\u1680' ||
			(r >= '\u2000' && r <= '\u2006') || (r >= '\u2008' && r <= '\u200a') ||
			r == '\u2028' || r == '\u2029' || r == '\u205f' || r == '\u3000') {
			return value
		}
	}
	return ""
}
