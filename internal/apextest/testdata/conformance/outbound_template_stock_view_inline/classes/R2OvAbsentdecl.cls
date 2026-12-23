public class R2OvAbsentdecl {
    public static String read() { String out;try{R2AbsentTmplView v;out='null:'+(v==null);}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} return out; }
}
