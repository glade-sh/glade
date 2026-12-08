@IsTest private class VersionProbe532096e45346 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
List<Database.SaveResult> r=EventBus.publish(new List<SObject>{new Account(Name='Synthetic')});o.put('success',r[0].isSuccess());o.put('errors',r[0].getErrors());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126EVENT_009|'+JSON.serialize(o));
}
}
