@IsTest private class G67T_NARROW {
static String pick(commercepayments.GatewayResponse r){return 'G';}
static String pick(commercepayments.SaleResponse r){return 'S';}
static String pick(commercepayments.AuthorizationReversalResponse r){return 'R';}
static commercepayments.GatewayResponse retS(commercepayments.SaleResponse s){return s;}
static commercepayments.GatewayResponse retR(commercepayments.AuthorizationReversalResponse s){return s;}
@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
commercepayments.SaleResponse s=new commercepayments.SaleResponse(); commercepayments.SaleResponse sn=null;
commercepayments.AuthorizationReversalResponse r=new commercepayments.AuthorizationReversalResponse(); commercepayments.AuthorizationReversalResponse rn=null;
o.put('concreteS',pick(retS(s))); o.put('nullS',pick(retS(sn))); o.put('concreteR',pick(retR(r))); o.put('nullR',pick(retR(rn)));
o.put('direct',pick(s)); o.put('directG',pick((commercepayments.GatewayResponse)s)); o.put('directNull',pick(sn));
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
