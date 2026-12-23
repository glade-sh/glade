public class R2OvAbsentinline {
    public static String read() { String out;try{List<SObject> r=[SELECT Id FROM R2AbsentTmplView LIMIT 1];out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
