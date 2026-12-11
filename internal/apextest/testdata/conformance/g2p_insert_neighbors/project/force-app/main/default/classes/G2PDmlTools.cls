public class G2PDmlTools {
    public static SObject draft(String name) {
        if(name=='Account') return new Account(Name='g2p-writable');
        if(name=='BlankAccount') return new Account();
        if(name=='BadAccount') return new Account(Name='g2p-validation');
        if(name=='Populated') return new AuthProvider(ExecutionUserId=UserInfo.getUserId());
        if(name=='Null') return null;
        Schema.SObjectType t=Schema.getGlobalDescribe().get(name);
        if(t==null) return null;
        return t.newSObject();
    }
    public static String result(Database.SaveResult r) {
        if(r==null) return 'null';
        List<String> pieces=new List<String>{String.valueOf(r.isSuccess()),String.valueOf(r.getId()!=null)};
        for(Database.Error e:r.getErrors()) pieces.add(String.valueOf(e.getStatusCode())+':'+e.getMessage()+':'+String.valueOf(e.getFields()));
        return String.join(pieces,':');
    }
    public static String describeResults(List<Database.SaveResult> results) {
        List<String> pieces=new List<String>();
        for(Database.SaveResult r:results) pieces.add(result(r));
        return String.join(pieces,'/');
    }
    public static String delta(Integer s,Integer r) {
        return '|dml='+String.valueOf(Limits.getDmlStatements()-s)+','+String.valueOf(Limits.getDmlRows()-r);
    }
}
