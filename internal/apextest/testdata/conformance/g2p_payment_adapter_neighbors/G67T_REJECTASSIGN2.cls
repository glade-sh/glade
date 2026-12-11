@IsTest private class G67T_REJECTASSIGN2 {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.GatewayResponse x=new commercepayments.SaleRequest(amt); o.put('x','compiled');
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
