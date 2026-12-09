package apextest

import (
	"fmt"
	"strconv"
	"strings"
)

func conformanceAPIs50Through68() []string {
	apis := make([]string, 0, 19)
	for api := 50; api <= 68; api++ {
		apis = append(apis, fmt.Sprintf("%d.0", api))
	}
	return apis
}

// expandFamilyVersionCoverage replays the observed rule between sampled APIs.
// The appended cases are extrapolations for Glade coverage, not native rows.
func expandFamilyVersionCoverage(rows [][]string) [][]string {
	type group struct {
		key     string
		samples map[int][]string
	}
	var groups []group
	byKey := map[string]int{}
	for _, row := range rows {
		if len(row) < 4 {
			continue
		}
		major, err := strconv.Atoi(strings.SplitN(row[1], ".", 2)[0])
		if err != nil {
			continue
		}
		key := row[0] + "\x00" + row[2]
		i, ok := byKey[key]
		if !ok {
			i = len(groups)
			byKey[key] = i
			groups = append(groups, group{key: key, samples: map[int][]string{}})
		}
		groups[i].samples[major] = row
	}
	for _, g := range groups {
		for api := 50; api <= 68; api++ {
			if _, exists := g.samples[api]; exists {
				continue
			}
			var selected []string
			for prior := api - 1; prior >= 50; prior-- {
				if sample, ok := g.samples[prior]; ok {
					selected = sample
					break
				}
			}
			if selected == nil {
				for next := api + 1; next <= 68; next++ {
					if sample, ok := g.samples[next]; ok {
						selected = sample
						break
					}
				}
			}
			if selected == nil {
				continue
			}
			clone := append([]string(nil), selected...)
			clone[1] = fmt.Sprintf("%d.0", api)
			rows = append(rows, clone)
		}
	}
	return rows
}
