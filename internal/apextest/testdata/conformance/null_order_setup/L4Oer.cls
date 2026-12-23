@IsTest private class L4Oer {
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
 @IsTest static void oe1_t_P() { go(new List<SObject>{mk('OutgoingEmail',true,new Map<String,Object>{})},true); }
 @IsTest static void oe2_t_P() { go(new List<SObject>{mk('OutgoingEmail',true,new Map<String,Object>{}),mk('OutgoingEmail',true,new Map<String,Object>{})},true); }
 @IsTest static void oe1_t_S() { go(new List<SObject>{mk('OutgoingEmail',true,new Map<String,Object>{})},false); }
 @IsTest static void oe2_t_S() { go(new List<SObject>{mk('OutgoingEmail',true,new Map<String,Object>{}),mk('OutgoingEmail',true,new Map<String,Object>{})},false); }
 @IsTest static void oeone_t() { one(mk('OutgoingEmail',true,new Map<String,Object>{}),'S'); }
 @IsTest static void oe1_f_P() { go(new List<SObject>{mk('OutgoingEmail',false,new Map<String,Object>{})},true); }
 @IsTest static void oe2_f_P() { go(new List<SObject>{mk('OutgoingEmail',false,new Map<String,Object>{}),mk('OutgoingEmail',false,new Map<String,Object>{})},true); }
 @IsTest static void oe1_f_S() { go(new List<SObject>{mk('OutgoingEmail',false,new Map<String,Object>{})},false); }
 @IsTest static void oe2_f_S() { go(new List<SObject>{mk('OutgoingEmail',false,new Map<String,Object>{}),mk('OutgoingEmail',false,new Map<String,Object>{})},false); }
 @IsTest static void oeone_f() { one(mk('OutgoingEmail',false,new Map<String,Object>{}),'S'); }
 @IsTest static void oe_mixFirst() { go(new List<SObject>{mk('OutgoingEmail',false,new Map<String,Object>{}),new Lead(LastName='L',Company='C')},false); }
 @IsTest static void oe_mixLast() { go(new List<SObject>{new Lead(LastName='L',Company='C'),mk('OutgoingEmail',false,new Map<String,Object>{})},false); }
 @IsTest static void oe_mixLastP() { go(new List<SObject>{new Lead(LastName='L',Company='C'),mk('OutgoingEmail',false,new Map<String,Object>{})},true); }
 @IsTest static void oer1_t_P() { go(new List<SObject>{mk('OutgoingEmailRelation',true,new Map<String,Object>{})},true); }
 @IsTest static void oer2_t_P() { go(new List<SObject>{mk('OutgoingEmailRelation',true,new Map<String,Object>{}),mk('OutgoingEmailRelation',true,new Map<String,Object>{})},true); }
 @IsTest static void oer1_t_S() { go(new List<SObject>{mk('OutgoingEmailRelation',true,new Map<String,Object>{})},false); }
 @IsTest static void oer2_t_S() { go(new List<SObject>{mk('OutgoingEmailRelation',true,new Map<String,Object>{}),mk('OutgoingEmailRelation',true,new Map<String,Object>{})},false); }
 @IsTest static void oerone_t() { one(mk('OutgoingEmailRelation',true,new Map<String,Object>{}),'S'); }
 @IsTest static void oer1_f_P() { go(new List<SObject>{mk('OutgoingEmailRelation',false,new Map<String,Object>{})},true); }
 @IsTest static void oer2_f_P() { go(new List<SObject>{mk('OutgoingEmailRelation',false,new Map<String,Object>{}),mk('OutgoingEmailRelation',false,new Map<String,Object>{})},true); }
 @IsTest static void oer1_f_S() { go(new List<SObject>{mk('OutgoingEmailRelation',false,new Map<String,Object>{})},false); }
 @IsTest static void oer2_f_S() { go(new List<SObject>{mk('OutgoingEmailRelation',false,new Map<String,Object>{}),mk('OutgoingEmailRelation',false,new Map<String,Object>{})},false); }
 @IsTest static void oerone_f() { one(mk('OutgoingEmailRelation',false,new Map<String,Object>{}),'S'); }
 @IsTest static void oer_mixFirst() { go(new List<SObject>{mk('OutgoingEmailRelation',false,new Map<String,Object>{}),new Lead(LastName='L',Company='C')},false); }
 @IsTest static void oer_mixLast() { go(new List<SObject>{new Lead(LastName='L',Company='C'),mk('OutgoingEmailRelation',false,new Map<String,Object>{})},false); }
 @IsTest static void oer_mixLastP() { go(new List<SObject>{new Lead(LastName='L',Company='C'),mk('OutgoingEmailRelation',false,new Map<String,Object>{})},true); }
 @IsTest static void oeoer() { go(new List<SObject>{mk('OutgoingEmail',false,new Map<String,Object>{}),mk('OutgoingEmailRelation',false,new Map<String,Object>{})},true); }
 @IsTest static void oerTyped2() { List<OutgoingEmailRelation> r=new List<OutgoingEmailRelation>{new OutgoingEmailRelation(),new OutgoingEmailRelation()}; String o; try { insert r; o='OK'; } catch(Exception e) { o=e.getTypeName()+' '+e.getMessage(); } System.assert(false,'R|'+o); }
}
