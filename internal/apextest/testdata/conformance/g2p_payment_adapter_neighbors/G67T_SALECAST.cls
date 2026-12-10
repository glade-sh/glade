@IsTest private class G67T_SALECAST {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.SaleRequest r=new commercepayments.SaleRequest(amt);
commercepayments.PaymentGatewayRequest g=r;
o.put('inst',g instanceof commercepayments.SaleRequest);
commercepayments.SaleRequest b=(commercepayments.SaleRequest)g; o.put('same',b===r); o.put('amt',b.amount);
Object ob=g; o.put('objinst',ob instanceof commercepayments.SaleRequest);
commercepayments.SaleResponse sp=new commercepayments.SaleResponse(); commercepayments.GatewayResponse gr=sp;
o.put('rinst',gr instanceof commercepayments.SaleResponse); o.put('rsame',((commercepayments.SaleResponse)gr)===sp);
try{Object x=(commercepayments.AuthorizationRequest)g; o.put('badreq','ok');}catch(Exception e){o.put('badreq',e.getTypeName());}
try{Object x=(commercepayments.AuthorizationResponse)gr; o.put('badresp','ok');}catch(Exception e){o.put('badresp',e.getTypeName());}
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
