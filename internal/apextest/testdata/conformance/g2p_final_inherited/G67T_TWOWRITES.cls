@IsTest private class G67T_TWOWRITES {
@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
o.put('value',new G67S_TWOWRITES().observe());
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
