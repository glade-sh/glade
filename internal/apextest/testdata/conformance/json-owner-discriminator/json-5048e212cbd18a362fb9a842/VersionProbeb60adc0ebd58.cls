@IsTest private class VersionProbeb60adc0ebd58 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Case c=(Case)JSON.deserialize('{"Owner":{"FirstName":"Ada","attributes":{"type":"User"}}}',Case.class);o.put('json',JSON.serialize(c));o.put('ownerType',String.valueOf(c.Owner.getSObjectType()));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126OWNER_001|'+JSON.serialize(o));
}
}
