package vm

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingInsertPrecedenceNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/messaging_insert_precedence/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 49 {
		t.Fatalf("incomplete Messaging precedence observations: %d rows, %v", len(rows), err)
	}

	const channel = `new MessagingChannel(DeveloperName='Synthetic', MasterLabel='Synthetic',
		MessageType='Text', MessagingPlatformKey='Synthetic')`
	const session = `new MessagingSession(Status='New')`
	const channelAttempt = "try { insert " + channel + "; } catch (DmlException ignored) {}\n"

	const whatsAppChannels = `
List<MessagingChannel> channels = new List<MessagingChannel>();
for (Integer i = 0; i < 2; i++) {
	channels.add(new MessagingChannel(DeveloperName='Synthetic'+i, MasterLabel='Synthetic',
		MessageType='WhatsApp', MessagingPlatformKey='Synthetic'+i, IsActive=false, PlatformType='Enhanced'));
}
`
	const channelUsages = `List<SObject> rows = new List<SObject>();
for (MessagingChannel parent : channels) {
	rows.add(new MessagingChannelUsage(MessagingChannelId=parent.Id, DeploymentType='Conversation',
		DeploymentStatus='New'));
}
`

	for _, row := range rows[1:] {
		api, route, name, status, message, fields := row[0], row[1], row[2], row[3], row[4], strings.Trim(row[5], "()")
		t.Run(api+"/"+route+"/"+name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			if name == "session_after_enabled_channel" || strings.HasPrefix(name, "usage_after_") {
				storage.ApplyOrgShape(&org, []string{"LiveMessageEnabled"})
			}
			for _, object := range []string{"Account", "MessagingChannel", "MessagingChannelUsage", "MessagingEndUser", "MessagingSession", "PermissionSet"} {
				storage.EnsureStandardObject(&org, object)
			}
			machine := New(nil)
			machine.SetOrg(&org)

			var source string
			insertMode := ""
			switch name {
			case "usage_after_channels", "usage_after_account", "usage_after_setup":
				if route == "test" {
					insertMode = " as system"
				}
				if name == "usage_after_channels" {
					source = whatsAppChannels + "insert" + insertMode + " channels;\n"
				} else {
					// Seed the channels in a separate transaction, as the native
					// probes do, to isolate the preceding Account or setup write.
					seed, err := CompileAnonymousWithOptions(whatsAppChannels+"insert channels;", CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := machine.Execute(seed); err != nil {
						t.Fatal(err)
					}
					source = "List<MessagingChannel> channels = [SELECT Id FROM MessagingChannel WHERE MasterLabel='Synthetic' WITH SYSTEM_MODE];\n"
					source += "System.assertEquals(2, channels.size());\n"
					if name == "usage_after_account" {
						source += "insert" + insertMode + " new Account(Name='Synthetic');\n"
					} else {
						source += "insert" + insertMode + " new PermissionSet(Name='UsageProbe', Label='UsageProbe');\n"
					}
				}
				source += channelUsages
			case "session_after_channel":
				source = channelAttempt + "List<SObject> rows = new List<SObject>{" + session + "};\n"
			case "session_after_enabled_channel":
				source = "insert " + channel + ";\nList<SObject> rows = new List<SObject>{" + session + "};\n"
			case "session_after_account_then_channel":
				source = "insert new Account(Name='Synthetic');\n" + channelAttempt + "List<SObject> rows = new List<SObject>{" + session + "};\n"
			case "channel_after_session":
				source = "try { insert " + session + "; } catch (DmlException ignored) {}\nList<SObject> rows = new List<SObject>{" + channel + "};\n"
			case "end_user_loaded", "end_user_loaded_system", "end_user_plain":
				constructor := "MessagingEndUser.SObjectType.newSObject(null, true)"
				if name == "end_user_plain" {
					constructor = "new MessagingEndUser()"
				}
				if name == "end_user_loaded_system" {
					insertMode = " as system"
				}
				source = "SObject row = " + constructor + `;
row.put('Name', 'Synthetic');
row.put('MessageType', 'Text');
row.put('MessagingPlatformKey', 'Synthetic');
List<SObject> rows = new List<SObject>{row};
`
			default:
				t.Fatalf("unknown capture %q", name)
			}
			if status == "OK" {
				source += "insert" + insertMode + " rows;\nSystem.assertEquals(2, [SELECT COUNT() FROM MessagingChannelUsage WHERE MessagingChannelId IN :channels]);"
			} else {
				source += `
Boolean caught = false;
try { insert` + insertMode + ` rows; } catch (DmlException ex) {
	caught = true;
	System.assertEquals(` + apexStringLiteral(message) + `, ex.getMessage());
	System.assertEquals(` + apexStringLiteral(status) + `, String.valueOf(ex.getDmlType(0)));
	System.assertEquals(` + apexStringLiteral(fields) + `, String.join(ex.getDmlFieldNames(0), ', '));
}
System.assert(caught, 'insert should fail');
`
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if route == "test" {
				machine.EnableTestContext()
				if err := machine.RegisterMethod(Method{ClassName: "MessagingInsertProbe", Name: "MessagingInsertProbe.runProbe", APIVersion: api, IsStatic: true, Access: "public", ReturnType: "void", Program: program}); err != nil {
					t.Fatal(err)
				}
				program, err = CompileAnonymous("MessagingInsertProbe.runProbe();")
				if err == nil {
					_, err = machine.ExecuteInClass(program, "MessagingInsertProbe")
				}
			} else {
				_, err = machine.Execute(program)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
