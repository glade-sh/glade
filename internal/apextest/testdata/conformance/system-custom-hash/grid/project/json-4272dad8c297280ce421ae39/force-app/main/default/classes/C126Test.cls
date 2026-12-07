@IsTest private class C126Test { @IsTest static void observe(){

Map<String,Object> o=new Map<String,Object>();try{
C126Composite a=new C126Composite();C126Composite b=new C126Composite();Map<C126Composite,String> m=new Map<C126Composite,String>{a=>'value'};o.put('firstHash',a.hashCode());o.put('secondHash',b.hashCode());o.put('found',m.containsKey(b));o.put('value',m.get(b));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
System.assert(false,'C126_RESULT|C126HASH_003|'+JSON.serialize(o));
}}