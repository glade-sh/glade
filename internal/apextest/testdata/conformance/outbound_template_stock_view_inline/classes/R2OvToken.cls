public class R2OvToken {
    public static String read() { String out;try{Schema.SObjectType v=OutboundEngagementTmplView.SObjectType;out=String.valueOf(v);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
