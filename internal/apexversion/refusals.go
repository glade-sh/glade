package apexversion

// NewRefusalsApply reports whether the refusals added after Glade 0.5.4 apply
// to code saved at these versions. Their rows are at API 50 and later, and
// Salesforce runs code saved before that as it was written, so such code keeps
// the 0.5.4 behavior unless a row below 50 shows the refusal. A refusal about a
// member of another class names the versions of both classes: without a row, it
// applies only if both are 50 or later. An empty version holds nothing back.
func NewRefusalsApply(saved ...string) bool {
	for _, version := range saved {
		if Before(version, MinSourceMajor) {
			return false
		}
	}
	return true
}
