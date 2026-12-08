@IsTest private class VersionProbe34871ad9d212 {
public class C166Value {public Long value=1;}
@IsTest static void probe() {

String r;final Map<String,C166Value> a=new Map<String,C166Value>{'k'=>new C166Value()};Long o=++a.get('k').value;r=String.valueOf(o)+'|'+String.valueOf(a.get('k').value);System.assert(false,'C126_RESULT|C166PF_058|'+JSON.serialize(new Map<String,Object>{'value'=>r}));
}
}
