 public class C166Observe071{ static void observe(){String r;final List<Double> a=new List<Double>{1};Double o=true?(a[0]--):0;r=String.valueOf(o)+'|'+String.valueOf(a[0]);System.assert(false,'C126_RESULT|C166PF_071|'+JSON.serialize(new Map<String,Object>{'value'=>r}));}
public static void oracleAnonymousBridge() { observe(); }
}