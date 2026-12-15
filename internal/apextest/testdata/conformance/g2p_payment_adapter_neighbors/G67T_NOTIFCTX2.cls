@IsTest private class G67T_NOTIFCTX2 {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
Object r=new commercepayments.SaleRequest(amt);
commercepayments.PaymentGatewayNotificationContext c=new commercepayments.PaymentGatewayNotificationContext((commercepayments.PaymentGatewayNotificationRequest)r);
o.put('built',c.getPaymentGatewayNotificationRequest()===r);
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
