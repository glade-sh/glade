 public class C166Observe073{ static void observe(){String r;final List<Decimal> a=new List<Decimal>{1};Decimal o=true?(--a[0]):0;r=String.valueOf(o)+'|'+String.valueOf(a[0]);System.assert(false,'C126_RESULT|C166PF_073|'+JSON.serialize(new Map<String,Object>{'value'=>r}));}
public static void oracleAnonymousBridge() { observe(); }
}