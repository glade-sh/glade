@IsTest private class VersionProbec4b213787196 {
class C126Key {public Integer n;public C126Key(Integer v){n=v;}public Boolean equals(Object x){return x instanceof C126Key && ((C126Key)x).n==n;}public Integer hashCode(){return 37;}}

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
C126Key k=new C126Key(7);o.put('direct',k.hashCode());o.put('system',System.hashCode(k));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126HASH_001|'+JSON.serialize(o));
}
}
