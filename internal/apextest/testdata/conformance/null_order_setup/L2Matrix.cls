@IsTest private class L2Matrix {
 static String save(List<SObject> rows, String mode) {
  Savepoint sp=Database.setSavepoint(); String o;
  try {
   if(mode=='stmt') insert rows; else if(mode=='one') insert rows[0]; else if(mode=='all') Database.insert(rows,true); 
   else { List<String> x=new List<String>(); for(Database.SaveResult s:Database.insert(rows,false)) x.add(s.isSuccess()?'OK':s.getErrors()[0].getStatusCode()+':'+s.getErrors()[0].getMessage()+':'+s.getErrors()[0].getFields()); o=String.join(x,';'); }
   if(o==null) o='OK';
  } catch(DmlException e) { o='DML '+e.getDmlType(0)+' idx'+e.getDmlIndex(0)+' '+e.getDmlFieldNames(0)+' '+e.getDmlMessage(0)+' / '+e.getMessage(); } catch(Exception e) { o=e.getTypeName()+' '+e.getMessage(); }
  Database.rollback(sp); return o;
 }
 static List<SObject> two(String type, Boolean loaded, Map<String,Object> v) { List<SObject> r=new List<SObject>(); for(Integer i=0;i<2;i++){ SObject s=Schema.getGlobalDescribe().get(type.toLowerCase()).newSObject(null,loaded); for(String k:v.keySet()) s.put(k,v.get(k)); r.add(s);} return r; }
 static void run(String type, Map<String,Map<String,Object>> shapes) {
  List<String> out=new List<String>();
  for(String n:shapes.keySet()) for(Boolean l:new List<Boolean>{true,false}) for(String m:MODES) out.add(type+' '+n+' loaded='+l+' '+m+' -> '+save(two(type,l,shapes.get(n)),m));
  System.assert(false,'MATRIX|'+String.join(out,'\n'));
 }
 static List<String> MODES=new List<String>{'stmt','one','all','part'};
 static FeedItem post() { Account a=new Account(Name='P'); insert a; FeedItem f=new FeedItem(ParentId=a.Id,Body='b'); insert f; return f; }
 @IsTest static void comment() {
  Id f=post().Id; Id u=UserInfo.getUserId();
  run('FeedComment',new Map<String,Map<String,Object>>{
   'plain'=>new Map<String,Object>{'FeedItemId'=>f,'CommentBody'=>'c'},
   'editor'=>new Map<String,Object>{'FeedItemId'=>f,'CommentBody'=>'c','LastEditById'=>u},
   'editorNull'=>new Map<String,Object>{'FeedItemId'=>f,'CommentBody'=>'c','LastEditById'=>null},
   'related'=>new Map<String,Object>{'FeedItemId'=>f,'CommentBody'=>'c','RelatedRecordId'=>null}});
 }
 @IsTest static void commentMissing() {
  Id f=post().Id; Id u=UserInfo.getUserId();
  run('FeedComment',new Map<String,Map<String,Object>>{
   'noPost'=>new Map<String,Object>{'CommentBody'=>'c'},
   'noBody'=>new Map<String,Object>{'FeedItemId'=>f},
   'none'=>new Map<String,Object>(),
   'noPostEditor'=>new Map<String,Object>{'CommentBody'=>'c','LastEditById'=>u},
   'userPost'=>new Map<String,Object>{'FeedItemId'=>u,'CommentBody'=>'c'}});
 }
 @IsTest static void workload() { run('Workload',new Map<String,Map<String,Object>>{'none'=>new Map<String,Object>()}); }
 @IsTest static void outgoing() { run('OutgoingEmail',new Map<String,Map<String,Object>>{'none'=>new Map<String,Object>()}); }
 @IsTest static void template() { run('EmailTemplate',new Map<String,Map<String,Object>>{'named'=>new Map<String,Object>{'Name'=>'T','DeveloperName'=>'T_X','TemplateType'=>'text','FolderId'=>UserInfo.getUserId(),'IsActive'=>true}}); }
}
