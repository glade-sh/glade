abstract class C126Base {public abstract String value();}
abstract class C126Derived extends C126Base {public abstract override String value();}
class C126TransportException extends Exception {}
Map<String,Object> o=new Map<String,Object>();try{
o.put('compiled',true);
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126ABSTRACT_001|'+JSON.serialize(o));