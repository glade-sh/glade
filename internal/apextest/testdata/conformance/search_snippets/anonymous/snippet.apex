// No field permission for Hidden__c: also the administrator cannot read it in user mode.
List<String> o=new List<String>();
for (String mode : new List<String>{'default','user','system'}) for (String target : new List<String>{'Case(Subject)','Snip__c(Name)'}) {
 String q='FIND {copper} RETURNING '+target+' WITH SNIPPET', name=target.substringBefore('(');
 try {
  Search.SearchResults r=mode=='default'?Search.find(q):Search.find(q,mode=='user'?AccessLevel.USER_MODE:AccessLevel.SYSTEM_MODE);
  List<String> rows=new List<String>();
  for (Search.SearchResult x : r.get(name)) {
   String s=String.valueOf(x.getSObject().get(name=='Case'?'Subject':'Name'))+'='+x.getSnippet();
   for (String f : new List<String>{'Hidden__c','Shown__c','Subject','Description','NoSuch__c'}) try { s+='/'+f+':'+x.getSnippet(f); } catch(Exception e) { s+='/'+f+':'+e.getTypeName()+' '+e.getMessage(); }
   rows.add(s);
  }
  rows.sort(); o.add(mode+' '+name+' '+String.join(rows,' ; '));
 } catch(Exception e) { o.add(mode+' '+name+' '+e.getTypeName()+' '+e.getMessage()); }
}
for (String s : o) System.debug('ROW|'+s);
