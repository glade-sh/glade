@IsTest private class G67T_SETBANK {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.BankPaymentMethodResponse b=new commercepayments.BankPaymentMethodResponse();
b.setBankType(commercepayments.BankType.values()[0]); o.put('bank',String.valueOf(1));
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
