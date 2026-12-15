@IsTest private class G67T_POSTAUTHARG {
static String take(commercepayments.GatewayResponse r){return r==null?'null':'ok';}
static String takeReq(commercepayments.PaymentGatewayRequest r){return r==null?'null':'ok';}
static commercepayments.GatewayResponse ret(commercepayments.PostAuthorizationResponse r){return r;}
@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.PostAuthorizationResponse ps=new commercepayments.PostAuthorizationResponse();
o.put('arg',take(ps)); o.put('ret',ret(ps)===ps); o.put('tok',take(new commercepayments.PaymentMethodTokenizationResponse()));
o.put('reqarg',takeReq(new commercepayments.PostAuthorizationRequest(amt)));
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
