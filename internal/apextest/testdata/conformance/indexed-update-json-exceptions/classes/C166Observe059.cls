 public class C166Observe059{ static void observe(){String r;final Double[] a=new Double[]{1};Double o=--a[0];r=String.valueOf(o)+'|'+String.valueOf(a[0]);System.assert(false,'C126_RESULT|C166PF_059|'+JSON.serialize(new Map<String,Object>{'value'=>r}));}
public static void oracleAnonymousBridge() { observe(); }
}