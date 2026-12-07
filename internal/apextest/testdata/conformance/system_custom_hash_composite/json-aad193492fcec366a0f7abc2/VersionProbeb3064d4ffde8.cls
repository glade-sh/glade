@IsTest private class VersionProbeb3064d4ffde8 {
class C126Key {public Integer n;public C126Key(Integer v){n=v;}public Boolean equals(Object x){return x instanceof C126Key && ((C126Key)x).n==n;}public Integer hashCode(){return 37;}}

class C126Composite {public C126Key child;public C126Composite(){child=new C126Key(7);}public Boolean equals(Object x){return x instanceof C126Composite && child.equals(((C126Composite)x).child);}public Integer hashCode(){return System.hashCode(child);}}

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
C126Composite a=new C126Composite();C126Composite b=new C126Composite();Map<C126Composite,String> m=new Map<C126Composite,String>{a=>'value'};o.put('firstHash',a.hashCode());o.put('secondHash',b.hashCode());o.put('found',m.containsKey(b));o.put('value',m.get(b));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126HASH_003|'+JSON.serialize(o));
}
}
