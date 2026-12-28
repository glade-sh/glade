Contact p = new Contact(LastName='Parent', Email='parent@example.invalid');
ParentSeed.save(p);
String answer = '';
for (Boolean hit : new List<Boolean>{true,false}) {
    for (String op : new List<String>{'insert','update'}) {
        for (String mode : new List<String>{'default','user','system'}) {
            Case c = new Case(Subject='Child', Origin='Phone', Status='New');
            String result = 'OK';
            try {
                if (op=='update') ParentSeed.save(c);
                c.Contact = new Contact(Email=hit ? p.Email : 'missing@example.invalid');
                if (op=='insert') {
                    if (mode=='default') insert c;
                    else if (mode=='user') insert as user c;
                    else insert as system c;
                } else {
                    if (mode=='default') update c;
                    else if (mode=='user') update as user c;
                    else update as system c;
                }
            } catch (DmlException e) { result = String.valueOf(e.getDmlStatusCode(0)); }
            catch (Exception e) { result = e.getTypeName(); }
            List<Case> found = [SELECT ContactId FROM Case WHERE Id=:c.Id];
            answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                found[0].ContactId==p.Id ? 'linked' : found[0].ContactId==null ? 'empty' : 'other')+'|';
        }
    }
}
System.assert(false,answer);
