@IsTest private class VersionProbed24e51cadae9 {

class C126TransportException extends Exception {}
@IsTest static void probe() {

Map<String,Object> o=new Map<String,Object>();try{
Schema.DescribeFieldResult f=Task.WhatId.getDescribe();o.put('relationship',f.getRelationshipName());o.put('targets',String.valueOf(f.getReferenceTo()));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
throw new C126TransportException('C126_RESULT|C126TASKCHILD_003|'+JSON.serialize(o));
}
}
