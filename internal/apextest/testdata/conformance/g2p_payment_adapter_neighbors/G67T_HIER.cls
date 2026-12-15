@IsTest private class G67T_HIER {

@IsTest static void run(){
Map<String,Object> o=new Map<String,Object>();Double amt=5.0;
try{
Object a=new commercepayments.SaleResponse(); Object b=new commercepayments.CaptureResponse(); Object c=new commercepayments.GatewayErrorResponse('1','m');
o.put('a',(a instanceof commercepayments.GatewayResponse)+'|'+(a instanceof commercepayments.CaptureResponse)+'|'+(b instanceof commercepayments.GatewayResponse)+'|'+(c instanceof commercepayments.GatewayResponse)+'|'+(c instanceof commercepayments.SaleResponse));
o.put('type',Type.forName('commercepayments.SaleResponse')==null?'null':String.valueOf(Type.forName('commercepayments.SaleResponse')));
Type gt=Type.forName('commercepayments.GatewayResponse'); o.put('assign',gt==null?'null':String.valueOf(gt.isAssignableFrom(Type.forName('commercepayments.SaleResponse'))));
o.put('newinst',Type.forName('commercepayments.SaleResponse')==null?'null':String.valueOf(Type.forName('commercepayments.SaleResponse').newInstance() instanceof commercepayments.GatewayResponse));
try{Object x=(commercepayments.CaptureResponse)a; o.put('bad','ok');}catch(Exception e){o.put('bad',e.getTypeName());}
}catch(Exception e){o.put('exc',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G67_RESULT|'+JSON.serialize(o));
}
}
