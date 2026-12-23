 public class C166Observe011{ static void observe(){String r;final List<Decimal> a=new List<Decimal>{1};Decimal o=a[0]--;r=String.valueOf(o)+'|'+String.valueOf(a[0]);System.assert(false,'C126_RESULT|C166PF_011|'+JSON.serialize(new Map<String,Object>{'value'=>r}));}
public static void oracleAnonymousBridge() { observe(); }
}