package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPersonRecordTypeIdentityNativeConformance(t *testing.T) {
	const fixture = "../../testdata/conformance/person_record_type_identity"
	rows, err := readTypeNamePinRowsForApextest(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	restore := EnableDiskCacheForTesting()
	t.Cleanup(restore)
	t.Cleanup(InvalidateRuntimeCaches)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			var expected []string
			rejections := map[string]string{}
			for _, row := range rows[1:] {
				if len(row) != 5 {
					t.Fatalf("invalid native row: %v", row)
				}
				if row[0] != api {
					continue
				}
				switch row[1] {
				case "anonymous":
					expected = append(expected, strings.Join(row[2:], "|"))
				case "metadata":
					if row[2] != "label" && row[2] != "namespace" {
						continue
					}
					message, rejected := strings.CutPrefix(row[4], "REJECTED: ")
					if !rejected {
						t.Fatalf("unexpected metadata result: %v", row)
					}
					rejections[row[2]+"/"+row[3]] = message
				}
			}
			if len(expected) != 12 {
				t.Fatalf("native rows = %d; want 12", len(expected))
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readFixtureFile(t, filepath.Join(fixture, "config/project-scratch-def.json")))
			for _, source := range []string{"force-app", "profile-source", "permission-source"} {
				err := filepath.WalkDir(filepath.Join(fixture, source), func(path string, entry os.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					rel, err := filepath.Rel(filepath.Join(fixture, source), path)
					if err != nil {
						return err
					}
					writeFile(t, filepath.Join(root, "force-app", rel), readFixtureFile(t, path))
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			class := readFixtureFile(t, filepath.Join(fixture, "IdentityProbeTest.cls"))
			for _, row := range expected {
				if !strings.Contains(class, row) {
					t.Fatalf("unasserted native row: %s", row)
				}
			}
			classFile := filepath.Join(root, "force-app/main/default/classes/IdentityProbeTest.cls")
			writeFile(t, classFile, class)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/IdentityProbeTest.cls-meta.xml"), strings.ReplaceAll(readFixtureFile(t, filepath.Join(fixture, "IdentityProbeTest.cls-meta.xml")), "<apiVersion>67.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>"))
			if api == "68.0" {
				// The native capture principal received IdentityAccess. At
				// API 68 user-mode inserts check that record-type grant.
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [IdentityAccess]\n")
			}
			index := loadTestIndex(t, root)
			t.Run("anonymous", func(t *testing.T) {
				org, err := OrgFromIndexWithConfiguredPermissions(index)
				if err != nil {
					t.Fatal(err)
				}
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				source := readFixtureFile(t, filepath.Join(fixture, "anonymous.apex")) + "\nSystem.assertEquals('" + strings.Join(expected, ";") + "',String.join(rows,';'));"
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := runner.newMachine().Execute(program); err != nil {
					t.Fatal(err)
				}
			})
			for _, route := range []string{"project", "disk_cold", "memory_warm", "disk_restored"} {
				t.Run(route, func(t *testing.T) {
					if route != "memory_warm" {
						InvalidateRuntimeCaches()
					}
					ResetPerfCounters()
					run := Run(index, Options{SelectedClasses: []string{"IdentityProbeTest"}, NoDiskCache: route == "project", Parallelism: 1, PerfCounters: true})
					if got := run.Summary(); got.Total != 1 || got.Passed != 1 || len(run.ExcludedClasses) != 0 {
						for _, suite := range run.Suites {
							for _, c := range suite.Cases {
								if c.Problem != nil {
									t.Logf("%s: %s", c.MethodName, c.Problem.Message)
								}
							}
						}
						t.Fatalf("record type identity: %+v excluded=%v", got, run.ExcludedClasses)
					}
					phases := SnapshotPerfCounters().Phases
					if route == "disk_restored" && phases.DiskCacheHits != 1 {
						t.Fatalf("disk cache not used: %+v", phases)
					}
					if route == "memory_warm" && phases.MemoryCacheHits != 1 {
						t.Fatalf("memory cache not used: %+v", phases)
					}
				})
			}
			if len(rejections) != 4 {
				t.Fatalf("native metadata rejections = %d; want 4", len(rejections))
			}
			for _, kind := range []string{"label", "namespace"} {
				for _, component := range []string{"Profiles", "PermissionSets"} {
					key := kind + "/" + component
					t.Run("rejected/"+key, func(t *testing.T) {
						want := rejections[key]
						if want == "" {
							t.Fatalf("missing native rejection for %s", key)
						}
						checkCacheRoutes := major == 50 || major == 68
						var prior *startupcache.Entry
						if checkCacheRoutes {
							if _, _, err := runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), true); err != nil {
								t.Fatalf("warm valid runtime: %v", err)
							}
							if major == 50 && key == "label/Profiles" {
								var err error
								prior, err = startupcache.Read(root, startupcache.SubdirTest)
								if err != nil || prior == nil {
									t.Fatalf("read valid runtime cache: %v", err)
								}
							}
						}
						dir := strings.ToLower(component)
						name := "IdentityReject." + strings.TrimSuffix(dir, "s") + "-meta.xml"
						file := filepath.Join(root, "force-app/main/default", dir, name)
						writeFile(t, file, readFixtureFile(t, filepath.Join(fixture, "rejected", key, name)))
						t.Cleanup(func() {
							if err := os.Remove(file); err != nil {
								t.Error(err)
							}
						})
						check := func(err error) {
							t.Helper()
							if err == nil || err.Error() != want {
								t.Fatalf("record type validation = %v, want %q", err, want)
							}
						}
						_, err := orgFromIndexWithError(index)
						check(err)

						// Reuse the index after editing only metadata. A valid earlier
						// runtime is already present in memory and on disk.
						if checkCacheRoutes {
							rejectedKey, _, err := runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), true)
							check(err)

							writeFile(t, classFile, class+"\n// Modified owner for an incremental load.\n")
							t.Cleanup(func() { writeFile(t, classFile, class) })
							updated := loadTestIndex(t, root)
							affected, ok := runtimePatchOneModifiedOwner(index, updated)
							if !ok {
								t.Fatal("expected one modified owner")
							}
							_, _, _, err = runtimeFromIndexTransition(index, updated, nil, newSourceCache(), true, nil, affected)
							check(err)
							writeFile(t, classFile, class)

							if prior != nil {
								// A pre-validation runtime could have been cached with
								// exactly this rejected metadata and its input hashes.
								input, err := validatedDiskRuntimeInput(index, nil)
								if err != nil {
									t.Fatal(err)
								}
								prior.Manifest = input.Manifest()
								prior.RuntimeKey = diskRuntimeCacheKey(index, rejectedKey, input)
								const previousABI = "apextest-runtime-v66"
								prior.RuntimeABI = previousABI
								if err := startupcache.Write(prior, startupcache.SubdirTest); err != nil {
									t.Fatal(err)
								}
								old, err := startupcache.ReadFreshRuntimeWithValidatedInput(root, startupcache.SubdirTest, startupcache.Version, previousABI, prior.RuntimeKey, input)
								if err != nil || old == nil {
									t.Fatalf("previous ABI cache must match the rejected inputs: %v", err)
								}
							}
							InvalidateRuntimeCaches()
							_, _, err = runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), true)
							check(err)
						}
					})
				}
			}
		})
	}
}
