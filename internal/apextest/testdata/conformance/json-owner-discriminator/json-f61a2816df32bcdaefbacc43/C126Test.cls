@IsTest private class C126Test { @IsTest static void observe(){

Map<String,Object> o=new Map<String,Object>();try{
Task t=(Task)JSON.deserialize('{"Owner":{"attributes":{"type":"User"},"FirstName":"Ada"}}',Task.class);o.put('json',JSON.serialize(t));
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
System.assert(false,'C126_RESULT|C126OWNER_008|'+JSON.serialize(o));
}}