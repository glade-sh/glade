public class R2OvConstruct {
    public static String read() { String out;try{SObject v=new OutboundEngagementTmplView();out=String.valueOf(v.getSObjectType());}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
