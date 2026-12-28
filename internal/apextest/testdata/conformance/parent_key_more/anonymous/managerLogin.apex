User p = [SELECT Id, Username, Email FROM User WHERE Id=:UserInfo.getUserId()];
String answer = '';
for (Boolean hit : new List<Boolean>{true,false}) {
    for (String op : new List<String>{'insert','update'}) {
        for (String mode : new List<String>{'default','user','system'}) {
            User c = ParentSeed.child();
            String result = 'OK';
            try {
                if (op=='update') ParentSeed.save(c);
                c.Manager = new User(Username=hit ? p.Username : 'missing@example.invalid');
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
            List<User> found = [SELECT ManagerId FROM User WHERE Id=:c.Id];
            answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                found[0].ManagerId==p.Id ? 'linked' : found[0].ManagerId==null ? 'empty' : 'other')+'|';
        }
    }
}
System.assert(false,answer);
