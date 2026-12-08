@IsTest private class VersionProbedb9a4ae39974 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Case c=(Case)JSON.deserialize('{"Owner":{"C126Missing":"Synthetic","attributes":{"type":"User"}}}',Case.class);o.put('json',JSON.serialize(c));o.put('ownerType',String.valueOf(c.Owner.getSObjectType()));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126OWNER_004|'+JSON.serialize(o));
}
}
