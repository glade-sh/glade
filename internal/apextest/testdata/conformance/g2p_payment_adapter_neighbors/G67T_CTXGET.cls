@IsTest private class G67T_CTXGET {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.SaleRequest r=new commercepayments.SaleRequest(amt);
commercepayments.PaymentGatewayContext c=new commercepayments.PaymentGatewayContext(r,commercepayments.RequestType.Sale);
o.put('saleSame',c.getPaymentRequest()===r); o.put('saleType',String.valueOf(c.getPaymentRequestType()));
commercepayments.AuthorizationReversalRequest v=new commercepayments.AuthorizationReversalRequest(amt,'ref');
commercepayments.PaymentGatewayContext d=new commercepayments.PaymentGatewayContext(v,commercepayments.RequestType.AuthorizationReversal);
o.put('revSame',d.getPaymentRequest()===v); o.put('revType',String.valueOf(d.getPaymentRequestType()));
commercepayments.PaymentGatewayContext m=new commercepayments.PaymentGatewayContext(r,commercepayments.RequestType.AuthorizationReversal);
o.put('mismatchSame',m.getPaymentRequest()===r); o.put('mismatchType',String.valueOf(m.getPaymentRequestType()));
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
