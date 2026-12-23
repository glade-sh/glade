public class R2OvCount {
    public static String read() { String out;try{Integer r=[SELECT COUNT() FROM OutboundEngagementTmplView];out='count:'+r;}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
