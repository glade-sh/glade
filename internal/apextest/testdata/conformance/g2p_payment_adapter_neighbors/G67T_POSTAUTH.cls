@IsTest private class G67T_POSTAUTH {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.PostAuthorizationRequest pr=new commercepayments.PostAuthorizationRequest(amt);
commercepayments.PaymentGatewayRequest g=pr; o.put('reqinst',g instanceof commercepayments.PostAuthorizationRequest); o.put('reqsame',((commercepayments.PostAuthorizationRequest)g)===pr);
commercepayments.PostAuthorizationResponse ps=new commercepayments.PostAuthorizationResponse(); commercepayments.GatewayResponse gr=ps;
o.put('respinst',gr instanceof commercepayments.PostAuthorizationResponse); o.put('respsame',((commercepayments.PostAuthorizationResponse)gr)===ps);
commercepayments.PaymentMethodTokenizationResponse ts=new commercepayments.PaymentMethodTokenizationResponse(); commercepayments.GatewayResponse tg=ts;
o.put('tokinst',tg instanceof commercepayments.PaymentMethodTokenizationResponse); o.put('toksame',((commercepayments.PaymentMethodTokenizationResponse)tg)===ts);
commercepayments.PaymentMethodTokenizationRequest tr=new commercepayments.PaymentMethodTokenizationRequest(null); commercepayments.PaymentGatewayRequest tq=tr;
o.put('tokreqinst',tq instanceof commercepayments.PaymentMethodTokenizationRequest);
try{Object x=(commercepayments.SaleResponse)tg; o.put('bad','ok');}catch(Exception e){o.put('bad',e.getTypeName());}
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
