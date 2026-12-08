@IsTest private class VersionProbe10ff811d356d {
class C126ThrowKey {public Integer hashCode(){throw new IllegalArgumentException('synthetic hash');}}

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
o.put('hash',System.hashCode(new C126ThrowKey()));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126HASH_004|'+JSON.serialize(o));
}
}
