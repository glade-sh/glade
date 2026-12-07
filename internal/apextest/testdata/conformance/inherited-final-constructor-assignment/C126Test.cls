@IsTest private class C126Test { @IsTest static void observe(){

Map<String,Object> o=new Map<String,Object>();try{
o.put('value',new C126Scope().observe());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
System.assert(false,'C126_RESULT|C126FINAL_004|'+JSON.serialize(o));
}}