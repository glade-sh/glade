@IsTest private class VersionProbec5a7cf2344b2 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Task t=(Task)JSON.deserialize('{"Owner":{"attributes":{"type":"User"},"FirstName":"Ada"}}',Task.class);o.put('json',JSON.serialize(t));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126OWNER_008|'+JSON.serialize(o));
}
}
