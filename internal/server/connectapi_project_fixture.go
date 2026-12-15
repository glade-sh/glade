package server

import (
	"net/http"
	"sync"

	"github.com/glade-sh/glade/internal/connectapifixture"
	"github.com/glade-sh/glade/internal/enterprise"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const connectAPIFixtureHeader = "X-Glade-ConnectApi-Fixture"

func (s *Server) visualforceRequestRuntime(w http.ResponseWriter) (*vm.VM, error) {
	return s.visualforceRequestRuntimeForOrg(w, s.Org)
}

// visualforceRequestRuntimeForOrg binds the request's ConnectApi project
// fixtures to a runtime over org. A nil w resolves fixtures without reporting
// them, for validate-only admission checks that write no response.
func (s *Server) visualforceRequestRuntimeForOrg(w http.ResponseWriter, org *storage.OrgState) (*vm.VM, error) {
	machine, err := s.visualforceRuntimeForOrg(org)
	if err != nil {
		return nil, err
	}
	if root := s.Source.Project.Root; root != "" {
		// Resolve one snapshot per request. Fixture changes take effect on the
		// next invocation without replacing the shared Apex runtime.
		load := sync.OnceValues(func() (*connectapifixture.Catalog, error) {
			return enterprise.LoadProjectConnectAPIFixtures(root)
		})
		report := func(string) {}
		if w != nil {
			report = func(id string) { w.Header().Add(connectAPIFixtureHeader, id) }
		}
		machine.SetConnectAPIProjectFixtures(load, report)
	}
	return machine, nil
}
