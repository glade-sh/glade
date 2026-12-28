public class EvalState {
    public static String text='old';
    public static String trail='';
    public static Account rec;
    public static String fill() { trail+='fill;'; rec=new Account(Name='filled'); return 'set'; }
    public static String errors(Account a) {
        if(a==null) return 'missing';
        String s='count='+a.getErrors().size();
        for(Database.Error e:a.getErrors()) s+='|'+e.getStatusCode()+'|message='+JSON.serialize(e.getMessage());
        return s;
    }
    public static String caught(Exception e) { return e.getTypeName()+'|'+e.getMessage(); }
}
