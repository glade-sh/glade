@IsTest private class G67T_NOTIFCTX {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.PaymentGatewayNotificationContext c=new commercepayments.PaymentGatewayNotificationContext(null);
o.put('nullReq',c.getPaymentGatewayNotificationRequest()==null);
commercepayments.SaleRequest r=new commercepayments.SaleRequest(amt);
o.put('other',String.valueOf(c.getPaymentGatewayNotificationRequest()));
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
