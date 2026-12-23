@IsTest(SeeAllData=false)
private without sharing class Ag7Gd {


 
 private static String obs(Exception e){
  List<String> ls=e.getMessage().trim().split('\n');String m=ls[ls.size()-1];
  if(m.contains('. If you'))m=m.substringBefore('. If you');
  String x=e.getTypeName().removeStart('System.')+'|'+m;
  if(e instanceof QueryException){
   Map<String,Set<String>> im=((QueryException)e).getInaccessibleFields();
   if(im!=null){List<String> ks=new List<String>(im.keySet());ks.sort();x+='|';
    for(String k:ks){List<String> fs=new List<String>(im.get(k));fs.sort();x+=k+':'+String.join(fs,',')+';';}}
  }
  return x;
 }
 private static String rowsOf(List<SObject> r){
  String x='ok '+r.size();
  if(!r.isEmpty()&&r[0] instanceof AggregateResult){Map<String,Object> p=r[0].getPopulatedFieldsAsMap();List<String> ks=new List<String>(p.keySet());ks.sort();for(String k:ks)x+=' '+k+'='+p.get(k);}
  return x;
 }
 private static User reader(){List<User> us=[SELECT Id FROM User WHERE LastName='V35IaReader' WITH SYSTEM_MODE];System.assertEquals(1,us.size(),'fixture unique reader');return us[0];}
 private static Id ia(){return [SELECT Id FROM V35Ia__c WHERE Name='ia1' WITH SYSTEM_MODE].Id;}
 private static Id acct(){return [SELECT Id FROM Account WHERE Name='v35ia child' WITH SYSTEM_MODE].Id;}
 private static Id opp(){return [SELECT Id FROM Opportunity WHERE Name='v35ia opp' WITH SYSTEM_MODE].Id;}
 private static Id task(){return [SELECT Id FROM Task WHERE Subject='v35ia task' WITH SYSTEM_MODE].Id;}
 @TestSetup static void setup(){
  System.runAs(new User(Id=UserInfo.getUserId())){
   Profile pr=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' WITH SYSTEM_MODE];
   User u=new User(Alias='v35ia',LastName='V35IaReader',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=pr.Id,Username='v35iareader.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid');insert as system u;
   PermissionSet ps=[SELECT Id FROM PermissionSet WHERE Name='V35IaReader' WITH SYSTEM_MODE];insert as system new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=ps.Id);
  }
  System.runAs(new User(Id=UserInfo.getUserId())){
   Profile sp=[SELECT Id FROM Profile WHERE Name='Standard User' WITH SYSTEM_MODE];
   insert as system new User(Alias='v35st',LastName='V35IaStd',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=sp.Id,Username='v35iastd.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid');
  }
  V35IaP__c p=new V35IaP__c(Name='p1',POk__c='a',PD1__c='b',PD2__c='c',Must__c='m');insert as system p;insert as system new V35IaM__c(Name='m1',Master__c=p.Id);
  V35IaX__c x=new V35IaX__c(Name='x1',XOk__c='a',XD__c='b');insert as system x;
  V35Ia__c r=new V35Ia__c(Name='ia1',Ok1__c='a',Ok2__c='b',Ok3__c='c',D1__c='d1',D2__c='d2',D3__c='d3',D4__c='d4',D5__c='d5',OkNum__c=1,DNum__c=2,OkDate__c=Date.today(),DDate__c=Date.today(),Parent__c=p.Id,DParent__c=p.Id,XRef__c=x.Id);insert as system r;
  insert as system new V35IaC__c(Name='c1',Ia__c=r.Id,COk__c='a',CD1__c='b',CD2__c='c');
  Account top=new Account(Name='v35ia top',AnnualRevenue=10);insert as system top;
  Account mid=new Account(Name='v35ia mid',AnnualRevenue=10,ParentId=top.Id);insert as system mid;
  Account a=new Account(Name='v35ia child',AccountNumber='n',AnnualRevenue=10,Description='d',Phone='1',ParentId=mid.Id);insert as system a;
  Opportunity op=new Opportunity(Name='v35ia opp',StageName='Prospecting',CloseDate=Date.today(),Amount=5,NextStep='n',LeadSource='Web',Description='d',AccountId=a.Id);insert as system op;
  insert as system new Task(Subject='v35ia task',Description='d',WhatId=a.Id,OwnerId=reader().Id);
 }
 private static User stdu(){return [SELECT Id FROM User WHERE LastName='V35IaStd' WITH SYSTEM_MODE];}
 // Forms without a captured row: "name|query". GROUP BY comes last, one query to
 // a method: a field that cannot be grouped is an uncatchable error.
 private static final List<String> QUERIES=new List<String>{
  'SetupEntityAccess.SetupEntity.Name max|SELECT MAX(SetupEntity.Name) m FROM SetupEntityAccess WITH SECURITY_ENFORCED ',
  'SetupEntityAccess.SetupEntity.Name ord|SELECT Id FROM SetupEntityAccess WITH SECURITY_ENFORCED ORDER BY SetupEntity.Name LIMIT 1',
  'RecordAction.Record.Name max|SELECT MAX(Record.Name) m FROM RecordAction WITH SECURITY_ENFORCED ',
  'RecordAction.Record.Name ord|SELECT Id FROM RecordAction WITH SECURITY_ENFORCED ORDER BY Record.Name LIMIT 1',
  'RecordActionHistory.ParentRecord.Name max|SELECT MAX(ParentRecord.Name) m FROM RecordActionHistory WITH SECURITY_ENFORCED ',
  'RecordActionHistory.ParentRecord.Name ord|SELECT Id FROM RecordActionHistory WITH SECURITY_ENFORCED ORDER BY ParentRecord.Name LIMIT 1',
  'Case.Source.Name sel|SELECT Id, Source.Name FROM Case WITH SECURITY_ENFORCED LIMIT 1',
  'Case.Source.Name whr|SELECT Id FROM Case WHERE Source.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'Case.Source.Name max|SELECT MAX(Source.Name) m FROM Case WITH SECURITY_ENFORCED ',
  'Case.Source.Name ord|SELECT Id FROM Case WITH SECURITY_ENFORCED ORDER BY Source.Name LIMIT 1',
  'KnowledgeArticleVersion.AssignedTo.Name sel|SELECT Id, AssignedTo.Name FROM KnowledgeArticleVersion WITH SECURITY_ENFORCED LIMIT 1',
  'KnowledgeArticleVersion.AssignedTo.Name whr|SELECT Id FROM KnowledgeArticleVersion WHERE AssignedTo.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'KnowledgeArticleVersion.AssignedTo.Name max|SELECT MAX(AssignedTo.Name) m FROM KnowledgeArticleVersion WITH SECURITY_ENFORCED ',
  'KnowledgeArticleVersion.AssignedTo.Name ord|SELECT Id FROM KnowledgeArticleVersion WITH SECURITY_ENFORCED ORDER BY AssignedTo.Name LIMIT 1',
  'CaseParticipant.Participant.Name sel|SELECT Id, Participant.Name FROM CaseParticipant WITH SECURITY_ENFORCED LIMIT 1',
  'CaseParticipant.Participant.Name whr|SELECT Id FROM CaseParticipant WHERE Participant.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'CaseParticipant.Participant.Name max|SELECT MAX(Participant.Name) m FROM CaseParticipant WITH SECURITY_ENFORCED ',
  'CaseParticipant.Participant.Name ord|SELECT Id FROM CaseParticipant WITH SECURITY_ENFORCED ORDER BY Participant.Name LIMIT 1',
  'ServiceRequest.ReportedBy.Name sel|SELECT Id, ReportedBy.Name FROM ServiceRequest WITH SECURITY_ENFORCED LIMIT 1',
  'ServiceRequest.ReportedBy.Name whr|SELECT Id FROM ServiceRequest WHERE ReportedBy.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'ServiceRequest.ReportedBy.Name max|SELECT MAX(ReportedBy.Name) m FROM ServiceRequest WITH SECURITY_ENFORCED ',
  'ServiceRequest.ReportedBy.Name ord|SELECT Id FROM ServiceRequest WITH SECURITY_ENFORCED ORDER BY ReportedBy.Name LIMIT 1',
  'ServiceAppointmentAttendee.Attendee.Name sel|SELECT Id, Attendee.Name FROM ServiceAppointmentAttendee WITH SECURITY_ENFORCED LIMIT 1',
  'ServiceAppointmentAttendee.Attendee.Name whr|SELECT Id FROM ServiceAppointmentAttendee WHERE Attendee.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'ServiceAppointmentAttendee.Attendee.Name max|SELECT MAX(Attendee.Name) m FROM ServiceAppointmentAttendee WITH SECURITY_ENFORCED ',
  'ServiceAppointmentAttendee.Attendee.Name ord|SELECT Id FROM ServiceAppointmentAttendee WITH SECURITY_ENFORCED ORDER BY Attendee.Name LIMIT 1',
  'SurveyInvitation.Participant.Name sel|SELECT Id, Participant.Name FROM SurveyInvitation WITH SECURITY_ENFORCED LIMIT 1',
  'SurveyInvitation.Participant.Name whr|SELECT Id FROM SurveyInvitation WHERE Participant.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'SurveyInvitation.Participant.Name max|SELECT MAX(Participant.Name) m FROM SurveyInvitation WITH SECURITY_ENFORCED ',
  'SurveyInvitation.Participant.Name ord|SELECT Id FROM SurveyInvitation WITH SECURITY_ENFORCED ORDER BY Participant.Name LIMIT 1',
  'SurveyResponse.Submitter.Name sel|SELECT Id, Submitter.Name FROM SurveyResponse WITH SECURITY_ENFORCED LIMIT 1',
  'SurveyResponse.Submitter.Name whr|SELECT Id FROM SurveyResponse WHERE Submitter.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'SurveyResponse.Submitter.Name max|SELECT MAX(Submitter.Name) m FROM SurveyResponse WITH SECURITY_ENFORCED ',
  'SurveyResponse.Submitter.Name ord|SELECT Id FROM SurveyResponse WITH SECURITY_ENFORCED ORDER BY Submitter.Name LIMIT 1',
  'SurveySubject.Parent.Name sel|SELECT Id, Parent.Name FROM SurveySubject WITH SECURITY_ENFORCED LIMIT 1',
  'SurveySubject.Parent.Name whr|SELECT Id FROM SurveySubject WHERE Parent.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'SurveySubject.Parent.Name max|SELECT MAX(Parent.Name) m FROM SurveySubject WITH SECURITY_ENFORCED ',
  'SurveySubject.Parent.Name ord|SELECT Id FROM SurveySubject WITH SECURITY_ENFORCED ORDER BY Parent.Name LIMIT 1',
  'SocialPost.Who.Name sel|SELECT Id, Who.Name FROM SocialPost WITH SECURITY_ENFORCED LIMIT 1',
  'SocialPost.Who.Name whr|SELECT Id FROM SocialPost WHERE Who.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'SocialPost.Who.Name max|SELECT MAX(Who.Name) m FROM SocialPost WITH SECURITY_ENFORCED ',
  'SocialPost.Who.Name ord|SELECT Id FROM SocialPost WITH SECURITY_ENFORCED ORDER BY Who.Name LIMIT 1',
  'SocialPersona.Parent.Name sel|SELECT Id, Parent.Name FROM SocialPersona WITH SECURITY_ENFORCED LIMIT 1',
  'SocialPersona.Parent.Name whr|SELECT Id FROM SocialPersona WHERE Parent.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'SocialPersona.Parent.Name max|SELECT MAX(Parent.Name) m FROM SocialPersona WITH SECURITY_ENFORCED ',
  'SocialPersona.Parent.Name ord|SELECT Id FROM SocialPersona WITH SECURITY_ENFORCED ORDER BY Parent.Name LIMIT 1',
  'WebCart.Account.Name sel|SELECT Id, Account.Name FROM WebCart WITH SECURITY_ENFORCED LIMIT 1',
  'WebCart.Account.Name whr|SELECT Id FROM WebCart WHERE Account.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'WebCart.Account.Name max|SELECT MAX(Account.Name) m FROM WebCart WITH SECURITY_ENFORCED ',
  'WebCart.Account.Name ord|SELECT Id FROM WebCart WITH SECURITY_ENFORCED ORDER BY Account.Name LIMIT 1',
  'Visit.Visitor.Name sel|SELECT Id, Visitor.Name FROM Visit WITH SECURITY_ENFORCED LIMIT 1',
  'Visit.Visitor.Name whr|SELECT Id FROM Visit WHERE Visitor.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'Visit.Visitor.Name max|SELECT MAX(Visitor.Name) m FROM Visit WITH SECURITY_ENFORCED ',
  'Visit.Visitor.Name ord|SELECT Id FROM Visit WITH SECURITY_ENFORCED ORDER BY Visitor.Name LIMIT 1',
  'IdentityDocument.RelatedLegalEntity.Name sel|SELECT Id, RelatedLegalEntity.Name FROM IdentityDocument WITH SECURITY_ENFORCED LIMIT 1',
  'IdentityDocument.RelatedLegalEntity.Name whr|SELECT Id FROM IdentityDocument WHERE RelatedLegalEntity.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'IdentityDocument.RelatedLegalEntity.Name max|SELECT MAX(RelatedLegalEntity.Name) m FROM IdentityDocument WITH SECURITY_ENFORCED ',
  'IdentityDocument.RelatedLegalEntity.Name ord|SELECT Id FROM IdentityDocument WITH SECURITY_ENFORCED ORDER BY RelatedLegalEntity.Name LIMIT 1',
  'AgentWork.WorkItem.Name sel|SELECT Id, WorkItem.Name FROM AgentWork WITH SECURITY_ENFORCED LIMIT 1',
  'AgentWork.WorkItem.Name whr|SELECT Id FROM AgentWork WHERE WorkItem.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'AgentWork.WorkItem.Name max|SELECT MAX(WorkItem.Name) m FROM AgentWork WITH SECURITY_ENFORCED ',
  'AgentWork.WorkItem.Name ord|SELECT Id FROM AgentWork WITH SECURITY_ENFORCED ORDER BY WorkItem.Name LIMIT 1',
  'VoiceCall.RelatedRecord.Name sel|SELECT Id, RelatedRecord.Name FROM VoiceCall WITH SECURITY_ENFORCED LIMIT 1',
  'VoiceCall.RelatedRecord.Name whr|SELECT Id FROM VoiceCall WHERE RelatedRecord.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'VoiceCall.RelatedRecord.Name max|SELECT MAX(RelatedRecord.Name) m FROM VoiceCall WITH SECURITY_ENFORCED ',
  'VoiceCall.RelatedRecord.Name ord|SELECT Id FROM VoiceCall WITH SECURITY_ENFORCED ORDER BY RelatedRecord.Name LIMIT 1',
  'VideoCall.RelatedRecord.Name sel|SELECT Id, RelatedRecord.Name FROM VideoCall WITH SECURITY_ENFORCED LIMIT 1',
  'VideoCall.RelatedRecord.Name whr|SELECT Id FROM VideoCall WHERE RelatedRecord.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'VideoCall.RelatedRecord.Name max|SELECT MAX(RelatedRecord.Name) m FROM VideoCall WITH SECURITY_ENFORCED ',
  'VideoCall.RelatedRecord.Name ord|SELECT Id FROM VideoCall WITH SECURITY_ENFORCED ORDER BY RelatedRecord.Name LIMIT 1',
  'CombinedAttachment.Parent.Name sel|SELECT Id, Parent.Name FROM CombinedAttachment WITH SECURITY_ENFORCED LIMIT 1',
  'CombinedAttachment.Parent.Name whr|SELECT Id FROM CombinedAttachment WHERE Parent.Name != null WITH SECURITY_ENFORCED LIMIT 1',
  'CombinedAttachment.Parent.Name max|SELECT MAX(Parent.Name) m FROM CombinedAttachment WITH SECURITY_ENFORCED ',
  'CombinedAttachment.Parent.Name ord|SELECT Id FROM CombinedAttachment WITH SECURITY_ENFORCED ORDER BY Parent.Name LIMIT 1',
  'CaseTeamMember.Member.Name ord|SELECT Id FROM CaseTeamMember WITH SECURITY_ENFORCED ORDER BY Member.Name LIMIT 1',
  'CaseTeamMember.Member.Name max|SELECT MAX(Member.Name) m FROM CaseTeamMember WITH SECURITY_ENFORCED ',
  'ContactRequest.Who.Name ord|SELECT Id FROM ContactRequest WITH SECURITY_ENFORCED ORDER BY Who.Name LIMIT 1',
  'ContactRequest.Who.Name max|SELECT MAX(Who.Name) m FROM ContactRequest WITH SECURITY_ENFORCED ',
  'CollaborationGroupRecord.Record.Name ord|SELECT Id FROM CollaborationGroupRecord WITH SECURITY_ENFORCED ORDER BY Record.Name LIMIT 1',
  'CollaborationGroupRecord.Record.Name max|SELECT MAX(Record.Name) m FROM CollaborationGroupRecord WITH SECURITY_ENFORCED ',
  'AccountFeed.InsertedBy.Name ord|SELECT Id FROM AccountFeed WITH SECURITY_ENFORCED ORDER BY InsertedBy.Name LIMIT 1',
  'AccountFeed.InsertedBy.Name max|SELECT MAX(InsertedBy.Name) m FROM AccountFeed WITH SECURITY_ENFORCED ',
  'child steps|SELECT Id, (SELECT Id, StepStatus, Actor.Name, OriginalActor.Name, Comments FROM StepsAndWorkitems) FROM ProcessInstance WITH SECURITY_ENFORCED',
  'child tasks_who|SELECT Id, (SELECT Id, Who.Name FROM Tasks) FROM Account WITH SECURITY_ENFORCED',
  'child tasks_who_ord|SELECT Id, (SELECT Id FROM Tasks ORDER BY Who.Name) FROM Account WITH SECURITY_ENFORCED',
  'child tasks_who_whr|SELECT Id, (SELECT Id FROM Tasks WHERE Who.Name != null) FROM Account WITH SECURITY_ENFORCED',
  'child tasks_what_type|SELECT Id, (SELECT Id, What.Type FROM Tasks) FROM Account WITH SECURITY_ENFORCED',
  'child events_who|SELECT Id, (SELECT Id, Who.Name FROM Events) FROM Account WITH SECURITY_ENFORCED',
  'child events_who_ord|SELECT Id, (SELECT Id FROM Events ORDER BY Who.Name) FROM Account WITH SECURITY_ENFORCED',
  'child shares|SELECT Id, (SELECT Id, UserOrGroup.Name FROM Shares) FROM Account WITH SECURITY_ENFORCED',
  'child notes|SELECT Id, (SELECT Id, Parent.Name FROM Notes) FROM Account WITH SECURITY_ENFORCED',
  'child lookup_id|SELECT Id, (SELECT Id, DParent__r.Id FROM DParent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_name|SELECT Id, (SELECT Id, DParent__r.Name FROM DParent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_whr|SELECT Id, (SELECT Id FROM Parent__r WHERE Parent__r.Name != null) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_whr2|SELECT Id, (SELECT Id FROM DParent__r WHERE DParent__r.Name != null) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_ord|SELECT Id, (SELECT Id FROM DParent__r ORDER BY DParent__r.Name) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child open_ord|SELECT Id, (SELECT Id FROM Parent__r ORDER BY Parent__r.Name) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child field_whr|SELECT Id, (SELECT Id FROM Parent__r WHERE D1__c != null) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child field_ord|SELECT Id, (SELECT Id FROM Parent__r ORDER BY D1__c) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child hidden_parent_field|SELECT Id, (SELECT Id, Parent__r.PD1__c FROM Parent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child rt_id|SELECT Id, (SELECT Id, RecordTypeId FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'child rt_name|SELECT Id, (SELECT Id, RecordType.Name FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'child owner_user|SELECT Id, (SELECT Id, Owner.Username FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'child owner_whr|SELECT Id, (SELECT Id FROM Contacts WHERE Owner.Secret__c != null) FROM Account WITH SECURITY_ENFORCED',
  'child owner_ord|SELECT Id, (SELECT Id FROM Contacts ORDER BY Owner.Profile.Name) FROM Account WITH SECURITY_ENFORCED',
  'SetupEntityAccess.SetupEntity.Name grp|SELECT COUNT(Id) c FROM SetupEntityAccess WITH SECURITY_ENFORCED GROUP BY SetupEntity.Name',
  'RecordAction.Record.Name grp|SELECT COUNT(Id) c FROM RecordAction WITH SECURITY_ENFORCED GROUP BY Record.Name',
  'RecordActionHistory.ParentRecord.Name grp|SELECT COUNT(Id) c FROM RecordActionHistory WITH SECURITY_ENFORCED GROUP BY ParentRecord.Name',
  'Case.Source.Name grp|SELECT COUNT(Id) c FROM Case WITH SECURITY_ENFORCED GROUP BY Source.Name',
  'KnowledgeArticleVersion.AssignedTo.Name grp|SELECT COUNT(Id) c FROM KnowledgeArticleVersion WITH SECURITY_ENFORCED GROUP BY AssignedTo.Name',
  'CaseParticipant.Participant.Name grp|SELECT COUNT(Id) c FROM CaseParticipant WITH SECURITY_ENFORCED GROUP BY Participant.Name',
  'ServiceRequest.ReportedBy.Name grp|SELECT COUNT(Id) c FROM ServiceRequest WITH SECURITY_ENFORCED GROUP BY ReportedBy.Name',
  'ServiceAppointmentAttendee.Attendee.Name grp|SELECT COUNT(Id) c FROM ServiceAppointmentAttendee WITH SECURITY_ENFORCED GROUP BY Attendee.Name',
  'SurveyInvitation.Participant.Name grp|SELECT COUNT(Id) c FROM SurveyInvitation WITH SECURITY_ENFORCED GROUP BY Participant.Name',
  'SurveyResponse.Submitter.Name grp|SELECT COUNT(Id) c FROM SurveyResponse WITH SECURITY_ENFORCED GROUP BY Submitter.Name',
  'SurveySubject.Parent.Name grp|SELECT COUNT(Id) c FROM SurveySubject WITH SECURITY_ENFORCED GROUP BY Parent.Name',
  'SocialPost.Who.Name grp|SELECT COUNT(Id) c FROM SocialPost WITH SECURITY_ENFORCED GROUP BY Who.Name',
  'SocialPersona.Parent.Name grp|SELECT COUNT(Id) c FROM SocialPersona WITH SECURITY_ENFORCED GROUP BY Parent.Name',
  'WebCart.Account.Name grp|SELECT COUNT(Id) c FROM WebCart WITH SECURITY_ENFORCED GROUP BY Account.Name',
  'Visit.Visitor.Name grp|SELECT COUNT(Id) c FROM Visit WITH SECURITY_ENFORCED GROUP BY Visitor.Name',
  'IdentityDocument.RelatedLegalEntity.Name grp|SELECT COUNT(Id) c FROM IdentityDocument WITH SECURITY_ENFORCED GROUP BY RelatedLegalEntity.Name',
  'AgentWork.WorkItem.Name grp|SELECT COUNT(Id) c FROM AgentWork WITH SECURITY_ENFORCED GROUP BY WorkItem.Name',
  'VoiceCall.RelatedRecord.Name grp|SELECT COUNT(Id) c FROM VoiceCall WITH SECURITY_ENFORCED GROUP BY RelatedRecord.Name',
  'VideoCall.RelatedRecord.Name grp|SELECT COUNT(Id) c FROM VideoCall WITH SECURITY_ENFORCED GROUP BY RelatedRecord.Name',
  'CombinedAttachment.Parent.Name grp|SELECT COUNT(Id) c FROM CombinedAttachment WITH SECURITY_ENFORCED GROUP BY Parent.Name',
  'CaseTeamMember.Member.Name grp|SELECT COUNT(Id) c FROM CaseTeamMember WITH SECURITY_ENFORCED GROUP BY Member.Name',
  'ContactRequest.Who.Name grp|SELECT COUNT(Id) c FROM ContactRequest WITH SECURITY_ENFORCED GROUP BY Who.Name',
  'CollaborationGroupRecord.Record.Name grp|SELECT COUNT(Id) c FROM CollaborationGroupRecord WITH SECURITY_ENFORCED GROUP BY Record.Name',
  'AccountFeed.InsertedBy.Name grp|SELECT COUNT(Id) c FROM AccountFeed WITH SECURITY_ENFORCED GROUP BY InsertedBy.Name'
 };
 private static void go(Integer start){
  List<String> o=new List<String>();
  for(Integer i=start;i<(start<105?Math.min(start+40,105):start+1);i++){
   String k=QUERIES[i].substringBefore('|');
   try{Database.query(QUERIES[i].substringAfter('|'));o.add(k+'=ok');}catch(Exception e){o.add(k+'='+obs(e));}
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void norQ000(){go(0);}
 @IsTest static void norQ040(){go(40);}
 @IsTest static void norQ080(){go(80);}
 @IsTest static void norQ105(){go(105);}
 @IsTest static void norQ106(){go(106);}
 @IsTest static void norQ107(){go(107);}
 @IsTest static void norQ108(){go(108);}
 @IsTest static void norQ109(){go(109);}
 @IsTest static void norQ110(){go(110);}
 @IsTest static void norQ111(){go(111);}
 @IsTest static void norQ112(){go(112);}
 @IsTest static void norQ113(){go(113);}
 @IsTest static void norQ114(){go(114);}
 @IsTest static void norQ115(){go(115);}
 @IsTest static void norQ116(){go(116);}
 @IsTest static void norQ117(){go(117);}
 @IsTest static void norQ118(){go(118);}
 @IsTest static void norQ119(){go(119);}
 @IsTest static void norQ120(){go(120);}
 @IsTest static void norQ121(){go(121);}
 @IsTest static void norQ122(){go(122);}
 @IsTest static void norQ123(){go(123);}
 @IsTest static void norQ124(){go(124);}
 @IsTest static void norQ125(){go(125);}
 @IsTest static void norQ126(){go(126);}
 @IsTest static void norQ127(){go(127);}
 @IsTest static void norQ128(){go(128);}
 @IsTest static void adaQ000(){System.runAs(new User(Id=UserInfo.getUserId())){go(0);}}
 @IsTest static void adaQ040(){System.runAs(new User(Id=UserInfo.getUserId())){go(40);}}
 @IsTest static void adaQ080(){System.runAs(new User(Id=UserInfo.getUserId())){go(80);}}
 @IsTest static void stdQ000(){System.runAs(stdu()){go(0);}}
 @IsTest static void stdQ040(){System.runAs(stdu()){go(40);}}
 @IsTest static void stdQ080(){System.runAs(stdu()){go(80);}}
 @IsTest static void rasQ000(){System.runAs(reader()){go(0);}}
 @IsTest static void rasQ040(){System.runAs(reader()){go(40);}}
 @IsTest static void rasQ080(){System.runAs(reader()){go(80);}}
}
