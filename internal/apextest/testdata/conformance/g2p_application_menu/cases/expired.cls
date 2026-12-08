@IsTest private class G2M1861ExpiredAPINUM {
private class ObservationException extends Exception {}
private static String readValue(){Set<String> both = new Set<String>{'G2MenuAlpha','G2MenuBeta'}; return G2MenuSupport.names([SELECT Name FROM AppMenuItem WHERE Name IN :both WITH SYSTEM_MODE]);}
@IsTest static void observe(){List<String> outp=new List<String>();

User person=G2MenuSupport.subject('Standard User'); Id permId=G2MenuSupport.perm();
System.runAs(person){outp.add(readValue());}
PermissionSetAssignment psa=new PermissionSetAssignment(AssigneeId=person.Id,PermissionSetId=permId);
psa.ExpirationDate=DateTime.now().addDays(-2);
Database.SaveResult sr=Database.insert(psa,false);
outp.add(sr.isSuccess() ? 'accepted' : String.valueOf(sr.getErrors()[0].getStatusCode()));
System.runAs(person){outp.add(readValue());}
User active=G2MenuSupport.subject('Standard User');G2MenuSupport.grant(active);
System.runAs(active){outp.add(readValue());}

throw new ObservationException('OBS{'+String.join(outp,';')+'}');
}}
