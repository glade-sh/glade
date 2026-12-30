package server

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The log that executeAnonymous returns holds the lines of the submitting
// transaction. Each future, Queueable and Finalizer it queued has an ApexLog of
// its own.
//
// NATIVE job_logs internal/server/testdata/soap_job_logs/org.tsv anonymous 62.0,68.0
func TestSOAPApexJobLogsNativeConformance(t *testing.T) {
	const dir = "testdata/soap_job_logs/"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	marks := regexp.MustCompile(`\|DEBUG\|(LG[^\n]*)`)
	ran := 0
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 9 {
			t.Fatalf("invalid org.tsv row %q", line)
		}
		kase, api, org, unit := cells[0], cells[1], cells[2], cells[5]
		if org != "A" || unit != "execute_anonymous_apex" {
			continue
		}
		ran++
		t.Run(api+"/"+kase, func(t *testing.T) {
			files := map[string]string{}
			for _, name := range []string{"LgQueue", "LgFinal", "LgFuture"} {
				files["classes/"+name+".cls"] = read("classes/" + name + ".cls")
			}
			h := soapCounterServer(t, api, files)
			defer h.Close()
			log, _ := soapAnonymousDebugResult(t, h, api, "Debugonly", read("cases/"+kase+".apex"), "true")
			var got []string
			for _, match := range marks.FindAllStringSubmatch(log, -1) {
				got = append(got, strings.ReplaceAll(match[1], "&#124;", "|"))
			}
			if want := []string{cells[7]}; !slices.Equal(got, want) {
				t.Errorf("caller log holds %q, native %q:\n%s", got, want, log)
			}
		})
	}
	if ran != 4 {
		t.Fatalf("ran %d rows", ran)
	}
}
