package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Source dependencies run in the same VM as the subscriber. Each class
// should read its own label, including after returning from the dependency.
func TestPackageLabelInDependencyApex(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	host, provider := labelSubscriber(t, "../provider", `
		@IsTest static void direct() {
			System.assertEquals('Package', garden.Notice.read());
			System.assertEquals('Subscriber', System.Label.MissingLabel);
		}
		@IsTest static void dynamicValue() {
			System.assertEquals('Package', garden.Notice.localValue());
			System.assertEquals('Subscriber', System.Label.get('', 'MissingLabel'));
		}
		@IsTest static void language() {
			System.assertEquals('Package', garden.Notice.english());
			System.assertEquals('Package', System.Label.garden.MissingLabel);
		}
		@IsTest static void translation() {
			System.assertEquals(true, garden.Notice.hasEnglish());
			System.assertEquals(false, System.Label.translationExists('', 'MissingLabel', 'en_US'));
		}`)
	writeNoticeLabel(t, host, "fr", "Subscriber")
	writeNoticeLabel(t, provider, "en_US", "Package")
	writeFile(t, filepath.Join(provider, "force-app/main/default/classes/Notice.cls"), `global class Notice {
		global static String read() { return System.Label.MissingLabel; }
		global static String localValue() { return System.Label.get(null, 'MissingLabel'); }
		global static String english() { return System.Label.get('', 'MissingLabel', 'en_US'); }
		global static Boolean hasEnglish() { return System.Label.translationExists('', 'MissingLabel', 'en_US'); }
	}`)
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			index := loadTestIndex(t, host)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			program, err := vm.CompileAnonymous(`
				System.assertEquals('Package', garden.Notice.read());
				System.assertEquals('Subscriber', System.Label.MissingLabel);
			`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := runner.execute(program); err != nil {
				t.Errorf("anonymous: %v", err)
			}
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if got := run.Summary(); got.Total != 4 || got.Passed != 4 {
				t.Fatalf("%+v, %s", got, firstRunProblem(run))
			}
		})
	}
}

// Installing a label in an offline dependency must not supply an absent
// subscriber label. See label_translation_empty/org.tsv:8-9.
func TestPackageLabelAbsentLocally(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	host, provider := labelSubscriber(t, "artifact:../garden.json", `
		static String read(String key) { return System.Label.get('', key, 'fr'); }
		@IsTest static void absent() {
			try { read('AbsentLabel'); System.assert(false, 'read a package label'); }
			catch (System.InvalidParameterValueException e) {
				System.assertEquals('Invalid or non-existent label: AbsentLabel', e.getMessage());
			}
		}
		@IsTest static void defaultLanguage() {
			try { System.Label.get(null, 'AbsentLabel'); System.assert(false, 'found a local label'); }
			catch (System.InvalidParameterValueException e) {
				System.assertEquals('Invalid or non-existent label: AbsentLabel', e.getMessage());
			}
		}
		@IsTest static void translation() {
			try { System.Label.translationExists('', 'AbsentLabel', 'fr'); System.assert(false, 'found a local translation'); }
			catch (System.InvalidParameterValueException e) {
				System.assertEquals('Invalid or non-existent label: AbsentLabel', e.getMessage());
			}
		}
		@IsTest static void qualified() {
			System.assertEquals('Package', System.Label.get('garden', 'AbsentLabel', 'fr'));
			System.assertEquals(true, System.Label.translationExists('garden', 'AbsentLabel', 'fr'));
		}`)
	writeFile(t, filepath.Join(provider, "force-app/main/default/labels/CustomLabels.labels-meta.xml"),
		`<CustomLabels><labels><fullName>AbsentLabel</fullName><language>fr</language><protected>false</protected><value>Package</value></labels></CustomLabels>`)
	buildNoticePackage(t, provider)
	for _, bound := range []bool{false, true} {
		for _, method := range []string{"absent", "defaultLanguage", "translation", "qualified"} {
			t.Run(fmt.Sprintf("bound=%t/%s", bound, method), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				run := Run(loadTestIndex(t, host), Options{SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
					t.Errorf("%+v, %s", got, firstRunProblem(run))
				}
			})
		}
	}
}
