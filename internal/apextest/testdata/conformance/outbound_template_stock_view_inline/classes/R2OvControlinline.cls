public class R2OvControlinline {
    public static String read() { String out;try{List<SObject> r=[SELECT Id FROM Account WHERE Id=null LIMIT 1];out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
