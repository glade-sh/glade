package server

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

const missingRightTest = `@IsTest private class MissingRightTest { @IsTest static void reads() {
  Profile p = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce'];
  User u = new User(Alias='hint', Email='deploy@example.com', LastName='deploy', Username='deploy@hint.example.com',
   ProfileId=p.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
  insert u;
  System.runAs(u) { List<Account> rows = [SELECT Id FROM Account WITH USER_MODE]; }
} }`

// The hint names users, records and permission sets, so only the log of the
// server has it, never the answer to the client.
func TestDeploymentTestHintIsOnlyLogged(t *testing.T) {
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	options := `{"checkOnly":true,"rollbackOnError":true,"singlePackage":true,"testLevel":"RunSpecifiedTests","runTests":["MissingRightTest"]}`
	answer := deployRunTestAnswer(t, deployRunTestServer(t), "62.0", deployRunTestBody(t, "62.0", options, map[string]string{"MissingRightTest": missingRightTest}))
	if !strings.Contains(answer, "MissingRightTest.reads|") || strings.Contains(answer, "Glade hint") {
		t.Errorf("answer: %q", answer)
	}
	if text := logged.String(); !strings.Contains(text, "MissingRightTest.reads: Glade hint: user deploy@hint.example.com") || !strings.Contains(text, "read object Account") {
		t.Errorf("log: %q", text)
	}
}
