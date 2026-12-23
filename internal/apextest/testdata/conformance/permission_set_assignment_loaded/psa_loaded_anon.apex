String tag = String.valueOf(Math.abs(Crypto.getRandomInteger()));
List<Id> ex = new List<Id>();
for (PermissionSet p : [SELECT Id FROM PermissionSet ORDER BY Id LIMIT 2]) ex.add(p.Id);
List<PermissionSetAssignment> rowsIn = new List<PermissionSetAssignment>();
for (Id setId : new List<Id>{null, ex[0], ex[1]}) {
    PermissionSetAssignment a = (PermissionSetAssignment) PermissionSetAssignment.SObjectType.newSObject(null, true);
    a.AssigneeId = UserInfo.getUserId();
    a.put('PermissionSetId', setId);
    rowsIn.add(a);
}
String outcome;
try { insert rowsIn; outcome = 'ok'; } catch (DmlException e) { outcome = e.getNumDml() + ':' + e.getDmlType(0) + ':' + String.join(e.getDmlFieldNames(0), ',') + ':' + e.getDmlMessage(0); }
SObject g = PermissionSetGroup.SObjectType.newSObject(null, true);
g.put('DeveloperName', 'PsaProbeGroupAnon' + tag);
g.put('MasterLabel', 'PsaProbeGroupAnon' + tag);
String groupOutcome;
try { insert g; groupOutcome = 'ok'; } catch (DmlException e) { groupOutcome = e.getDmlType(0) + ':' + String.join(e.getDmlFieldNames(0), ',') + ':' + e.getDmlMessage(0); }
List<PermissionSet> sets = new List<PermissionSet>{new PermissionSet(Name = 'PsaAnonA' + tag, Label = 'PsaAnonA' + tag)};
insert sets;
Database.SaveResult renamed = Database.update(new PermissionSet(Id = sets[0].Id, Name = 'zz null probe'), false);
String nameOutcome = renamed.isSuccess() ? 'ok' : String.valueOf(renamed.getErrors()[0].getStatusCode()) + ':' + renamed.getErrors()[0].getMessage();
System.debug('OBS psa=' + outcome + '|psg=' + groupOutcome + '|name=' + nameOutcome);
