@IsTest private class VersionProbefab8b206ad2f {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Case c=(Case)JSON.deserialize('{"Owner":{"Name":"Synthetic","attributes":{"type":"Account"}}}',Case.class);o.put('json',JSON.serialize(c));o.put('ownerType',String.valueOf(c.Owner.getSObjectType()));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126OWNER_003|'+JSON.serialize(o));
}
}
