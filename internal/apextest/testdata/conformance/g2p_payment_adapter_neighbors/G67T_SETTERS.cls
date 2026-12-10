@IsTest private class G67T_SETTERS {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.SaleResponse r=new commercepayments.SaleResponse();
r.setRetryDecision(commercepayments.RetryDecision.NonRetriable); o.put('retryDecision',String.valueOf(1)); o.put('retryStr',String.valueOf(r));
r.setRetryCategory(commercepayments.RetryCategory.values()[0]); o.put('retryCat',String.valueOf(1));
commercepayments.CardPaymentMethodResponse card=new commercepayments.CardPaymentMethodResponse(); card.setCardLastFour('1234'); o.put('card',String.valueOf(1));
commercepayments.PaymentMethodDetailsResponse d=new commercepayments.PaymentMethodDetailsResponse(); d.setCardPaymentMethod(card); o.put('details',String.valueOf(1));
commercepayments.ClientResponse cl=new commercepayments.ClientResponse('t',new Map<String,Object>()); cl.setGatewayToken('u'); o.put('token',cl.getGatewayToken());
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
