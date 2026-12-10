@IsTest private class G67T_REVCAST {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.AuthorizationReversalRequest r=new commercepayments.AuthorizationReversalRequest(amt,'ref');
commercepayments.PaymentGatewayRequest g=r;
o.put('inst',g instanceof commercepayments.AuthorizationReversalRequest);
commercepayments.AuthorizationReversalRequest b=(commercepayments.AuthorizationReversalRequest)g; o.put('same',b===r); o.put('auth',b.paymentAuthorizationId);
commercepayments.AuthorizationReversalResponse sp=new commercepayments.AuthorizationReversalResponse(); commercepayments.GatewayResponse gr=sp;
o.put('rinst',gr instanceof commercepayments.AuthorizationReversalResponse); o.put('rsame',((commercepayments.AuthorizationReversalResponse)gr)===sp);
try{Object x=(commercepayments.SaleRequest)g; o.put('badreq','ok');}catch(Exception e){o.put('badreq',e.getTypeName());}
try{Object x=(commercepayments.SaleResponse)gr; o.put('badresp','ok');}catch(Exception e){o.put('badresp',e.getTypeName());}
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
