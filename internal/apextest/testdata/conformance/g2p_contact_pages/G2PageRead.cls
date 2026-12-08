@RestResource(urlMapping='/gatePage/*') global with sharing class G2PageRead {
 @HttpGet global static String observe(){
  Map<String,String> p=RestContext.request.params;
  PageReference page=new PageReference('/apex/G2'+p.get('page')+p.get('v'));
  if(p.get('page')=='Single') page.getParameters().put('id',p.get('id'));
  try{
   String body=page.getContent().toString();
   return 'rendered='+body.contains('G2'+(p.get('page')=='Single'?'SINGLE':'LIST')+'[')+',read='+body.contains('Indexed Read')+',hidden='+body.contains('Indexed Hidden');
  }catch(Exception ex){return 'exception='+ex.getTypeName()+'/'+ex.getMessage();}
 }
}