package gladecli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

const cpuRiskArtifactFlag = "--cpu-risk-json"

type testArtifactOutputs []cliArtifactDestination

func validateTestArtifactOutputs(destinations []cliArtifactDestination) (testArtifactOutputs, error) {
	var outputs testArtifactOutputs
	var paths []string
	for _, destination := range destinations {
		if destination.Path == "" {
			continue
		}
		path, err := filepath.Abs(destination.Path)
		if err != nil {
			return nil, fmt.Errorf("resolve %s artifact destination: %w", destination.Name, err)
		}
		for i, previous := range outputs {
			if paths[i] == path {
				return nil, sameTestArtifactPath(previous, destination)
			}
			// The CPU-risk writer passes the cleaned parent to MkdirAll.
			// Compare that exact directory with a report's file path.
			if previous.Name == cpuRiskArtifactFlag && !hasParentPathComponent(destination.Path) &&
				(pathContains(path, filepath.Dir(paths[i])) ||
					(!hasParentPathComponent(previous.Path) && pathContains(paths[i], filepath.Dir(path)))) {
				return nil, usageErrorf("%s and %s must use different paths; one output path contains the other", previous.Name, destination.Name)
			}
		}
		paths = append(paths, path)
		outputs = append(outputs, destination)
	}
	return outputs, outputs.check()
}

func hasParentPathComponent(path string) bool {
	return strings.Contains("/"+filepath.ToSlash(path)+"/", "/../")
}

func sameTestArtifactPath(first, second cliArtifactDestination) error {
	return usageErrorf("%s and %s must use different paths; they resolve to the same path", first.Name, second.Name)
}

func (outputs testArtifactOutputs) check() error {
	if len(outputs) < 2 {
		return nil
	}
	infos := make([]os.FileInfo, len(outputs))
	for i, output := range outputs {
		// Use the name the writer passes to the kernel, including any "..".
		info, err := os.Stat(output.Path)
		if err != nil {
			// The corresponding writer reports access and other I/O errors.
			continue
		}
		for j, previous := range infos[:i] {
			if previous != nil && os.SameFile(previous, info) {
				return sameTestArtifactPath(outputs[j], output)
			}
		}
		infos[i] = info
	}
	return nil
}

// Some writers make parent directories first. Check again at the open, since
// creating a directory can make a previously missing output name resolve.
func (outputs testArtifactOutputs) create(path string) (*os.File, error) {
	if err := outputs.check(); err != nil {
		return nil, err
	}
	return os.Create(path)
}

func (outputs testArtifactOutputs) writeFile(path string, data []byte, mode os.FileMode) error {
	return outputs.write(func() error { return os.WriteFile(path, data, mode) })
}

func (outputs testArtifactOutputs) write(write func() error) error {
	if len(outputs) < 2 {
		return write()
	}
	if err := outputs.check(); err != nil {
		return err
	}
	if err := write(); err != nil {
		return err
	}
	// Creation can make another destination resolve for the first time.
	// Check while the first report is intact, before a later writer opens it.
	return outputs.check()
}

func pathContains(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func readOnlyArtifactError(output cliArtifactDestination) error {
	return fmt.Errorf("%s output must be outside the project when --read-only is used", output.Name)
}

func validateReadOnlyCPURiskPath(root, effectiveRoot, path string) error {
	for _, candidate := range []string{root, effectiveRoot} {
		projectRoot, err := resolveCLIArtifactDestination(candidate)
		if err != nil {
			continue // The existing read-only validation handles root errors.
		}
		if resolvesInsideReadOnlyProject(projectRoot, path) {
			return readOnlyArtifactError(cliArtifactDestination{Name: cpuRiskArtifactFlag})
		}
		// The writer may create the cleaned parent even when the raw file
		// path reaches a different directory through a symlink and "..".
		parent := filepath.Dir(path)
		if _, err := os.Stat(parent); os.IsNotExist(err) && resolvesInsideReadOnlyProject(projectRoot, parent) {
			return readOnlyArtifactError(cliArtifactDestination{Name: cpuRiskArtifactFlag})
		}
	}
	return nil
}

func resolvesInsideReadOnlyProject(root, path string) bool {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		resolved, err = resolveReadOnlyTestOutputPath(path)
	}
	if err != nil {
		// An absent file may still have a resolvable raw parent.
		parent, _ := filepath.Split(path)
		resolved, err = filepath.EvalSymlinks(parent)
	}
	if err != nil {
		return false
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return false
	}
	if pathContains(root, resolved) {
		return true
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		return false
	}
	for ancestor := resolved; ; ancestor = filepath.Dir(ancestor) {
		if info, err := os.Stat(ancestor); err == nil && os.SameFile(rootInfo, info) {
			return true
		}
		if filepath.Dir(ancestor) == ancestor {
			return false
		}
	}
}

func validateReadOnlyTestArtifactIdentities(root string, p *project.Project, outputs ...cliArtifactDestination) error {
	type existingOutput struct {
		destination cliArtifactDestination
		info        os.FileInfo
	}
	var existing []existingOutput
	for _, output := range outputs {
		if output.Path != "" {
			if info, err := os.Stat(output.Path); err == nil {
				existing = append(existing, existingOutput{output, info})
			}
		}
	}
	if len(existing) == 0 {
		return nil
	}
	check := func(paths []string) error {
		for _, path := range paths {
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			for _, output := range existing {
				if os.SameFile(info, output.info) {
					return readOnlyArtifactError(output.destination)
				}
			}
		}
		return nil
	}
	for _, base := range []string{root, p.Root} {
		if err := check([]string{
			filepath.Join(base, "glade.yml"),
			filepath.Join(base, "sfdx-project.json"),
			filepath.Join(base, ".forceignore"),
			filepath.Join(base, ".glade", "test", "last-failed.json"),
			defaultCLIDurationHistoryPath(base),
		}); err != nil {
			return err
		}
	}
	// These lists contain the source, while the compiler also reads its
	// companion metadata. Both are inputs even in an external package.
	for _, sources := range [][]string{p.ApexFiles, p.VisualforceComponentFiles, p.VisualforcePageFiles} {
		for _, source := range sources {
			if err := check([]string{source + "-meta.xml"}); err != nil {
				return err
			}
		}
	}
	// Use the files the project loader has already identified.
	for _, files := range [][]string{
		p.ApexFiles, p.ObjectFiles, p.FieldFiles, p.FieldSetFiles, p.RecordTypeFiles,
		p.ValidationRuleFiles, p.LabelFiles, p.TranslationFiles,
		p.StaticResourceFiles, p.StaticResourceMetas, p.DataCategoryGroupFiles,
		p.CachePartitionFiles, p.PlatformEventChannelMemberFiles, p.DataWeaveFiles, p.DataWeaveMetas,
		p.ContentAssetFiles, p.ContentAssetMetas, p.EmailTemplateFiles, p.EmailServiceFiles,
		p.FolderFiles, p.ReportFiles, p.DashboardFiles, p.PaymentGatewayProviderFiles,
		p.NamedCredentialFiles, p.RemoteSiteFiles, p.CustomPermissionFiles, p.CustomMetadataFiles,
		p.FeatureParameterFiles, p.AutoResponseRuleFiles, p.ApprovalProcessFiles, p.AssignmentRuleFiles,
		p.WorkflowFiles, p.FlowFiles, p.OwnerSharingRuleFiles, p.GroupFiles, p.QueueFiles, p.RoleFiles,
		p.ProfileFiles, p.NetworkFiles, p.SiteFiles, p.ExperienceBundleMetaFiles, p.PermissionSetFiles, p.PermissionSetGroupFiles,
		p.MutingPermissionSetFiles, p.BusinessHoursSettingsFiles, p.SharingSettingsFiles, p.SharingSetFiles,
		p.MatchingRuleFiles, p.DuplicateRuleFiles, p.PermissionAssignmentFiles, p.ListViewFiles,
		p.LayoutFiles, p.CompactLayoutFiles, p.TabFiles, p.WebLinkFiles, p.QuickActionFiles,
		p.GlobalValueSetFiles, p.StandardValueSetFiles, p.ValueSetTranslationFiles,
		p.FlexiPageFiles, p.ApplicationFiles, p.VisualforcePageFiles, p.VisualforceComponentFiles,
		p.AuraFiles, p.LWCFiles, p.LWCHTMLFiles, p.LWCCSSFiles, p.LWCMetaFiles, p.MessageChannelFiles,
		p.ForceIgnored, p.ForceIgnoreConfigs,
	} {
		if err := check(files); err != nil {
			return err
		}
	}
	return nil
}
