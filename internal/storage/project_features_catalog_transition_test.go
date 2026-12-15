package storage

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestCommunitiesProjectReplacesPlainDeveloperDescribeShape(t *testing.T) {
	org := NewOrgState()
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"})
	if slices.Contains(org.Features, project.PlainDeveloperDescribeShape) {
		t.Fatal("Communities project retained the plain Developer describe policy")
	}
	if !org.HasFeature("Communities") {
		t.Fatal("missing Communities feature")
	}
}

func TestProjectDescribeShapeAfterEnterpriseUpdate(t *testing.T) {
	developer := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	enterprise := []string{project.StandardFieldEditionEnterprise}
	for _, route := range []string{"ApplyOrgShape", "ApplyFixture"} {
		t.Run(route, func(t *testing.T) {
			org := NewOrgState()
			ApplyProjectOrgShape(&org, append(developer, project.PlainDeveloperDescribeShape))
			if !org.HasFeature(project.PlainDeveloperDescribeShape) {
				t.Fatal("plain Developer describe shape was not set")
			}
			if route == "ApplyOrgShape" {
				ApplyOrgShape(&org, enterprise)
			} else if err := ApplyFixture(&org, Fixture{Org: FixtureOrg{Features: enterprise}}); err != nil {
				t.Fatal(err)
			}
			if !org.HasFeature(project.StandardFieldEditionEnterprise) {
				t.Fatal("Enterprise edition was not applied")
			}

			ApplyProjectOrgShape(&org, developer)
			if !org.HasFeature(project.PlainDeveloperDescribeShape) || org.HasFeature(project.StandardFieldEditionEnterprise) {
				t.Fatal("edition-only Developer lost its plain describe shape")
			}
			ApplyProjectOrgShape(&org, enterprise)
			if org.HasFeature(project.PlainDeveloperDescribeShape) {
				t.Fatal("Enterprise project retained the plain Developer describe shape")
			}
		})
	}
}
