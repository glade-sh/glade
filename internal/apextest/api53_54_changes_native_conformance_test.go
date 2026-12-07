package apextest

import "testing"

func TestDescribeAccessAPI5354NativeConformance(t *testing.T) {
	probes := map[string]savedValueProbe{
		"describe_access": {class: "DescribeAccess", source: `@IsTest
private class DescribeAccess {
    // G-53-54-06 (describe leg): isAccessible() for custom settings and
    // custom metadata types turns permission-checked at 54.0.
    @IsTest
    static void probe() {
        String adminObs = String.valueOf(Schema.sObjectType.Gl_Cset__c.isAccessible())
            + ',' + String.valueOf(Schema.sObjectType.Gl_Cmdt__mdt.isAccessible());
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        User u = new User(
            Alias = 'glade02',
            Email = 'glade@example.com',
            EmailEncodingKey = 'UTF-8',
            LastName = 'Capture',
            LanguageLocaleKey = 'en_US',
            LocaleSidKey = 'en_US',
            ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'glade2-' + UserInfo.getUserName() + '.cap');
        insert u;
        System.runAs(u) {
            String userObs;
            try {
                userObs = String.valueOf(Schema.sObjectType.Gl_Cset__c.isAccessible())
                    + ',' + String.valueOf(Schema.sObjectType.Gl_Cmdt__mdt.isAccessible());
            } catch (Exception e) {
                userObs = 'EX=' + e.getTypeName() + ':' + e.getMessage().left(90);
            }
            System.assert(false, 'DESC_OBS|admin=[' + adminObs + ']|user=[' + userObs + ']');
        }
    }
}
`,
			files: map[string]string{
				"force-app/main/default/objects/Gl_Cset__c/Gl_Cset__c.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="urn:metadata.soap.sforce.com/2006/04/metadata">
    <customSettingsType>List</customSettingsType>
    <label>Gl Cset</label>
    <visibility>Public</visibility>
</CustomObject>
`,
				"force-app/main/default/objects/Gl_Cmdt__mdt/Gl_Cmdt__mdt.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="urn:metadata.soap.sforce.com/2006/04/metadata">
    <label>Gl Cmdt</label>
    <pluralLabel>Gl Cmdts</pluralLabel>
    <visibility>Public</visibility>
</CustomObject>
`,
			}},
	}
	replaySavedValueProbes(t, "api53_54_changes", probes, len(releaseGateAPIs()))
}
