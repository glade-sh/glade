public class R2OvName {
    public static String read() { String out;try{List<SObject> r=[SELECT Id,Name FROM OutboundEngagementTmplView LIMIT 1];out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
