public class R2OvSchematoken {
    public static String read() { String out;try{Schema.SObjectType v=Schema.SObjectType.OutboundEngagementTmplView.getSObjectType();out=String.valueOf(v);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
