public class R2OvTyped {
    public static String read() { String out;try{List<OutboundEngagementTmplView> r=[SELECT Id FROM OutboundEngagementTmplView LIMIT 1];out='rows:'+r.size();}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
