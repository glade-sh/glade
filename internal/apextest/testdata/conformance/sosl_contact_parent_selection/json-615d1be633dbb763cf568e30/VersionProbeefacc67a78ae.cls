@IsTest private class VersionProbeefacc67a78ae {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
List<List<SObject>> r=[FIND 'Synthetic' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];o.put('groups',r.size());o.put('count',r[0].size());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126SOSL_001|'+JSON.serialize(o));
}
}
