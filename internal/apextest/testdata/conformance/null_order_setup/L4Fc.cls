@IsTest private class L4Fc {
 static SObject mk(String t, Boolean loaded, Map<String,Object> v) { SObject s=Schema.getGlobalDescribe().get(t.toLowerCase()).newSObject(null,loaded); for(String k:v.keySet()) s.put(k,v.get(k)); return s; }
 static void go(List<SObject> rows, Boolean part) { String o; try { if(part) { List<String> x=new List<String>(); for(Database.SaveResult s:Database.insert(rows,false)) x.add(s.isSuccess()?'OK':s.getErrors()[0].getStatusCode()+':'+s.getErrors()[0].getMessage()+':'+s.getErrors()[0].getFields()); o=String.join(x,';'); } else { insert rows; o='OK'; } } catch(DmlException e) { o='DML '+e.getDmlType(0)+' idx'+e.getDmlIndex(0)+' '+e.getDmlFieldNames(0)+' '+e.getDmlMessage(0); } catch(Exception e) { o=e.getTypeName()+' '+e.getMessage(); } System.assert(false,'R|'+o); }
 static Id lead() { Lead l=new Lead(LastName='L',Company='C'); insert l; return l.Id; }
 static Id con() { Contact l=new Contact(LastName='L'); insert l; return l.Id; }
 static Id acc() { Account a=new Account(Name='P'); insert a; return a.Id; }
 static Id post() { FeedItem f=new FeedItem(ParentId=acc(),Body='b'); insert f; return f.Id; }
 static Id cv() { ContentVersion v=new ContentVersion(Title='t',PathOnClient='t.txt',VersionData=Blob.valueOf('x')); insert v; return v.Id; }
 static Id wt() { SObject s=mk('WorkThanks',false,new Map<String,Object>{'Message'=>'m','GiverId'=>UserInfo.getUserId()}); insert s; return s.Id; }
 static String pop(SObject row) { Map<String,Object> m=row.getPopulatedFieldsAsMap(); String o=''; for(String k:m.keySet()) o+=k+'='+String.valueOf(m.get(k))+','; return o; }
 static void one(SObject r, String mode) { String o; try { if(mode=='P') { Database.SaveResult s=Database.insert(r,false); o=s.isSuccess()?'OK':s.getErrors()[0].getStatusCode()+':'+s.getErrors()[0].getMessage()+':'+s.getErrors()[0].getFields(); } else if(mode=='A') { Database.insert(r); o='OK'; } else { insert r; o='OK'; } } catch(DmlException e) { o='DML '+e.getDmlType(0)+' idx'+e.getDmlIndex(0)+' '+e.getDmlFieldNames(0)+' '+e.getDmlMessage(0); } catch(Exception e) { o=e.getTypeName()+' '+e.getMessage(); } System.assert(false,'R|'+o); }
 static Id me() { return UserInfo.getUserId(); }
 static FeedComment tc(Id p) { return new FeedComment(FeedItemId=p,CommentBody='c'); }
 static SObject fc(Id p, Boolean l) { return mk('FeedComment',l,new Map<String,Object>{'FeedItemId'=>p,'CommentBody'=>'c'}); }
 static Id stock() { return Database.query('SELECT Id FROM CaseFeed ORDER BY Id LIMIT 1')[0].Id; }
 static Id other() { Profile p=[SELECT Id FROM Profile WHERE Name='Standard User']; User u=new User(ProfileId=p.Id,LastName='o',Alias='o',Email='o@example.invalid',Username='o'+Crypto.getRandomInteger()+'@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT'); System.runAs(new User(Id=UserInfo.getUserId())) { insert u; } return u.Id; }
 @IsTest static void typedEd_S() { FeedComment c=tc(post()); c.LastEditById=me(); one(c,'S'); }
 @IsTest static void ctorEd_S() { one(new FeedComment(FeedItemId=post(),CommentBody='c',LastEditById=me()),'S'); }
 @IsTest static void ctor_S() { one(tc(post()),'S'); }
 @IsTest static void otherEd_S() { Id o=other(); FeedComment c=tc(post()); c.LastEditById=o; one(c,'S'); }
 @IsTest static void relEd_S() { Id a=acc(); SObject c=fc(post(),false); c.put('LastEditById',me()); c.put('RelatedRecordId',a); one(c,'S'); }
 @IsTest static void relOnly_S() { Id a=acc(); SObject c=fc(post(),false); c.put('RelatedRecordId',a); one(c,'S'); }
 @IsTest static void thread_S() { Id p=post(); FeedComment f=tc(p); insert f; SObject c=fc(p,false); c.put('ThreadParentId',f.Id); one(c,'S'); }
 @IsTest static void threadEd_S() { Id p=post(); FeedComment f=tc(p); insert f; SObject c=fc(p,false); c.put('LastEditById',me()); c.put('ThreadParentId',f.Id); one(c,'S'); }
 @IsTest static void clone_S() { one(fc(post(),true).clone(false,true),'S'); }
 @IsTest static void deepList_S() { one(new List<SObject>{fc(post(),true)}.deepClone(false)[0],'S'); }
 @IsTest static void stock_S() { one(fc(stock(),false),'S'); }
 @IsTest static void stockEd_S() { SObject c=fc(stock(),false); c.put('LastEditById',me()); one(c,'S'); }
 @IsTest static void stockRich_S() { SObject c=fc(stock(),false); c.put('IsRichText',false); one(c,'S'); }
 @IsTest static void stockAfter_S() { Id s=stock(); post(); one(fc(s,false),'S'); }
 @IsTest static void edDate_S() { SObject c=fc(post(),false); c.put('LastEditDate',System.now()); one(c,'S'); }
 @IsTest static void typedEd_A() { FeedComment c=tc(post()); c.LastEditById=me(); one(c,'A'); }
 @IsTest static void ctorEd_A() { one(new FeedComment(FeedItemId=post(),CommentBody='c',LastEditById=me()),'A'); }
 @IsTest static void ctor_A() { one(tc(post()),'A'); }
 @IsTest static void otherEd_A() { Id o=other(); FeedComment c=tc(post()); c.LastEditById=o; one(c,'A'); }
 @IsTest static void relEd_A() { Id a=acc(); SObject c=fc(post(),false); c.put('LastEditById',me()); c.put('RelatedRecordId',a); one(c,'A'); }
 @IsTest static void relOnly_A() { Id a=acc(); SObject c=fc(post(),false); c.put('RelatedRecordId',a); one(c,'A'); }
 @IsTest static void thread_A() { Id p=post(); FeedComment f=tc(p); insert f; SObject c=fc(p,false); c.put('ThreadParentId',f.Id); one(c,'A'); }
 @IsTest static void threadEd_A() { Id p=post(); FeedComment f=tc(p); insert f; SObject c=fc(p,false); c.put('LastEditById',me()); c.put('ThreadParentId',f.Id); one(c,'A'); }
 @IsTest static void clone_A() { one(fc(post(),true).clone(false,true),'A'); }
 @IsTest static void deepList_A() { one(new List<SObject>{fc(post(),true)}.deepClone(false)[0],'A'); }
 @IsTest static void stock_A() { one(fc(stock(),false),'A'); }
 @IsTest static void stockEd_A() { SObject c=fc(stock(),false); c.put('LastEditById',me()); one(c,'A'); }
 @IsTest static void stockRich_A() { SObject c=fc(stock(),false); c.put('IsRichText',false); one(c,'A'); }
 @IsTest static void stockAfter_A() { Id s=stock(); post(); one(fc(s,false),'A'); }
 @IsTest static void edDate_A() { SObject c=fc(post(),false); c.put('LastEditDate',System.now()); one(c,'A'); }
 @IsTest static void typedEd_P() { FeedComment c=tc(post()); c.LastEditById=me(); one(c,'P'); }
 @IsTest static void ctorEd_P() { one(new FeedComment(FeedItemId=post(),CommentBody='c',LastEditById=me()),'P'); }
 @IsTest static void ctor_P() { one(tc(post()),'P'); }
 @IsTest static void otherEd_P() { Id o=other(); FeedComment c=tc(post()); c.LastEditById=o; one(c,'P'); }
 @IsTest static void relEd_P() { Id a=acc(); SObject c=fc(post(),false); c.put('LastEditById',me()); c.put('RelatedRecordId',a); one(c,'P'); }
 @IsTest static void relOnly_P() { Id a=acc(); SObject c=fc(post(),false); c.put('RelatedRecordId',a); one(c,'P'); }
 @IsTest static void thread_P() { Id p=post(); FeedComment f=tc(p); insert f; SObject c=fc(p,false); c.put('ThreadParentId',f.Id); one(c,'P'); }
 @IsTest static void threadEd_P() { Id p=post(); FeedComment f=tc(p); insert f; SObject c=fc(p,false); c.put('LastEditById',me()); c.put('ThreadParentId',f.Id); one(c,'P'); }
 @IsTest static void clone_P() { one(fc(post(),true).clone(false,true),'P'); }
 @IsTest static void deepList_P() { one(new List<SObject>{fc(post(),true)}.deepClone(false)[0],'P'); }
 @IsTest static void stock_P() { one(fc(stock(),false),'P'); }
 @IsTest static void stockEd_P() { SObject c=fc(stock(),false); c.put('LastEditById',me()); one(c,'P'); }
 @IsTest static void stockRich_P() { SObject c=fc(stock(),false); c.put('IsRichText',false); one(c,'P'); }
 @IsTest static void stockAfter_P() { Id s=stock(); post(); one(fc(s,false),'P'); }
 @IsTest static void edDate_P() { SObject c=fc(post(),false); c.put('LastEditDate',System.now()); one(c,'P'); }
 @IsTest static void stockList_t() { go(new List<SObject>{fc(stock(),false)},true); }
 @IsTest static void relTwo_t() { Id a=acc(); Id p=post(); SObject x=fc(p,false); x.put('RelatedRecordId',a); SObject y=fc(p,false); y.put('RelatedRecordId',a); go(new List<SObject>{x,y},true); }
 @IsTest static void wtTwo_t() { Id a=wt(); Id p=post(); SObject x=fc(p,false); x.put('RelatedRecordId',a); SObject y=fc(p,false); y.put('RelatedRecordId',a); go(new List<SObject>{x,y},true); }
 @IsTest static void wtTwoUser_t() { Id a=wt(); SObject x=fc(me(),false); x.put('RelatedRecordId',a); SObject y=fc(me(),false); y.put('RelatedRecordId',a); go(new List<SObject>{x,y},true); }
 @IsTest static void userTwo_t() { go(new List<SObject>{fc(me(),false),fc(me(),false)},true); }
 @IsTest static void edTwo_t() { Id p=post(); SObject x=fc(p,false); x.put('LastEditById',me()); SObject y=fc(p,false); go(new List<SObject>{x,y},true); }
 @IsTest static void stockList_f() { go(new List<SObject>{fc(stock(),false)},false); }
 @IsTest static void relTwo_f() { Id a=acc(); Id p=post(); SObject x=fc(p,false); x.put('RelatedRecordId',a); SObject y=fc(p,false); y.put('RelatedRecordId',a); go(new List<SObject>{x,y},false); }
 @IsTest static void wtTwo_f() { Id a=wt(); Id p=post(); SObject x=fc(p,false); x.put('RelatedRecordId',a); SObject y=fc(p,false); y.put('RelatedRecordId',a); go(new List<SObject>{x,y},false); }
 @IsTest static void wtTwoUser_f() { Id a=wt(); SObject x=fc(me(),false); x.put('RelatedRecordId',a); SObject y=fc(me(),false); y.put('RelatedRecordId',a); go(new List<SObject>{x,y},false); }
 @IsTest static void userTwo_f() { go(new List<SObject>{fc(me(),false),fc(me(),false)},false); }
 @IsTest static void edTwo_f() { Id p=post(); SObject x=fc(p,false); x.put('LastEditById',me()); SObject y=fc(p,false); go(new List<SObject>{x,y},false); }
}
