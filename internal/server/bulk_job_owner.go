package server

import (
	"net/http"

	"github.com/glade-sh/glade/internal/storage"
)

// mayUseBulkJob reports whether the caller may read or change a Bulk job. Its
// results hold records or uploaded rows. Salesforce documents that a job can be
// aborted by its creator and by a user with Manage Data Integrations. Whether
// the same holds for reading was not captured, so reading follows that rule.
func (s *Server) mayUseBulkJob(r *http.Request, creator storage.ID) bool {
	if s.ownsHandle(r, creator) {
		return true
	}
	user := s.currentUser(r, "")
	return s.unrestrictedUser(user) || s.accessIndexes.ForUser(*s.Org, user, storage.DefaultRESTAPIVersion).UserPermission("ManageDataIntegrations")
}

func (s *Server) findBulkIngestJob(r *http.Request, id string) (bulkIngestJob, bool) {
	job, ok := s.lookupBulkIngestJob(id)
	if !ok || !s.mayUseBulkJob(r, job.creator) {
		return bulkIngestJob{}, false
	}
	return job, true
}

func (s *Server) findBulkV1Job(r *http.Request, id string) (bulkV1Job, bool) {
	job, ok := s.bulkV1Jobs[id]
	if !ok || !s.mayUseBulkJob(r, job.creator) {
		return bulkV1Job{}, false
	}
	return job, true
}
