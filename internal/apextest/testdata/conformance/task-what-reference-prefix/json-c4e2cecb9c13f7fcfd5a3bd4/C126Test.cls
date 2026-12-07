@IsTest private class C126Test { @IsTest static void observe(){

Map<String,Object> o=new Map<String,Object>();try{
Schema.DescribeFieldResult f=Task.WhatId.getDescribe();o.put('relationship',f.getRelationshipName());o.put('targets',String.valueOf(f.getReferenceTo()));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
System.assert(false,'C126_RESULT|C126TASKCHILD_003|'+JSON.serialize(o));
}}