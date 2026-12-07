@IsTest private class VersionProbe620ff9e14ffa {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
List<String> r=new List<String>();for(Schema.ChildRelationship c:Account.SObjectType.getDescribe().getChildRelationships()){if(c.getChildSObject()==Task.SObjectType){r.add(String.valueOf(c.getField())+'|'+String.valueOf(c.getRelationshipName()));}}r.sort();o.put('relationships',r);
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126TASKCHILD_001|'+JSON.serialize(o));
}
}
