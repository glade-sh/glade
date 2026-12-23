package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func publishingServiceMachine() *VM {
	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, []string{"Knowledge", "KnowledgeEnabled"})
	storage.EnsureStandardObject(&org, "Knowledge__kav")
	storage.EnsureStandardObject(&org, "Knowledge__ka")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(storage.Record{ID: storage.DefaultUserID, Object: "User", Fields: map[string]storage.Value{
		"UserPermissionsKnowledgeUser": storage.BooleanValue(true), "PermissionsEditKnowledge": storage.BooleanValue(true),
	}})
	return machine
}

func runPublishingCall(t *testing.T, machine *VM, api, call, exception, message string) {
	t.Helper()
	source := fmt.Sprintf(`String got = 'ok';
try { KbManagement.PublishingService.%s; } catch (Exception e) { got = e.getTypeName() + ':' + e.getMessage(); }
System.assertEquals('%s:' + want, got);`, call, exception)
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine.Globals["want"] = String(message)
	if _, err := machine.Execute(program); err != nil {
		t.Errorf("%s: %v", call, err)
	}
}

// A null and a set date, and an Id of either static type, reach the state
// check of an article that does not exist; publishing_date_arguments covers
// the articles that do.
// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1KbALUnk archOn 50.0-68.0
func TestPublishingDateArgumentDirectVM(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, id := range []string{"'kA0000000000001'", "(Id)'kA0000000000001'", "articleId"} {
			for _, date := range []string{"null", "Datetime.now()"} {
				t.Run(api+"/"+id+"/"+date, func(t *testing.T) {
					machine := publishingServiceMachine()
					machine.Globals["articleId"] = platformScalar("Id", "kA0000000000001")
					runPublishingCall(t, machine, api, "archiveOnlineArticle("+id+", "+date+")", "System.HandledException", knowledgeActionMessage)
				})
			}
		}
	}
}

// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1KbALUnk 50.0-68.0
func TestPublishingServiceUnknownArticle(t *testing.T) {
	const handled, invalid = "System.HandledException", "System.InvalidParameterValueException"
	for _, test := range []struct{ call, exception, message string }{
		{"publishArticle(id, true)", handled, knowledgeActionMessage},
		{"archiveOnlineArticle(id, Datetime.now())", handled, knowledgeActionMessage},
		{"scheduleForPublication(id, Datetime.now())", handled, knowledgeActionMessage},
		{"cancelScheduledArchivingOfArticle(id)", handled, knowledgeActionMessage},
		{"cancelScheduledPublicationOfArticle(id)", invalid, knowledgeInvalidIDMessage},
		{"editOnlineArticle(id, false)", invalid, knowledgeInvalidIDMessage},
		{"editArchivedArticle(id)", invalid, knowledgeInvalidIDMessage},
		{"restoreOldVersion(id, 1)", invalid, knowledgeInvalidIDMessage},
		{"assignDraftArticleTask(id, '005000000000001AAA', 'Review', Datetime.now(), true)", invalid, knowledgeInvalidIDMessage},
		{"completeTranslation(id)", handled, knowledgeTranslationMessage},
		{"setTranslationToIncomplete(id)", handled, knowledgeTranslationMessage},
		{"submitForTranslation(id, 'fr', 'French', Datetime.now())", handled, knowledgeTranslationMessage},
		{"editPublishedTranslation(id, 'fr', false)", handled, knowledgeTranslationMessage},
		{"assignDraftTranslationTask(id, 'fr', 'Review', Datetime.now(), true)", handled, knowledgeTranslationMessage},
	} {
		machine := publishingServiceMachine()
		machine.Globals["id"] = String("kA0000000000001")
		runPublishingCall(t, machine, "68.0", test.call, test.exception, test.message)
	}
}
