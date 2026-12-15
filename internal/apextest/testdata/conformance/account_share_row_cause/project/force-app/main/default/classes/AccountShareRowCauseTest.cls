@IsTest private without sharing class AccountShareRowCauseTest {
 static String shareReason(Id accountId, Id groupId, String cause) {
  AccountShare share = new AccountShare(AccountId=accountId, UserOrGroupId=groupId,
   AccountAccessLevel='Read', OpportunityAccessLevel='None', CaseAccessLevel='None');
  if (cause != null) share.RowCause = cause;
  try {
   insert share;
   return [SELECT RowCause FROM AccountShare WHERE Id=:share.Id].RowCause;
  } catch (DmlException e) {
   return e.getTypeName() + ': ' + e.getMessage();
  }
 }
 @IsTest static void accountRowCauses() {
  Group recipients = new Group(Name='API50 Capture Recipients',Type='Regular');
  System.runAs(new User(Id=UserInfo.getUserId())) { insert recipients; }
  List<Account> accounts = new List<Account>{
   new Account(Name='API50 custom'),new Account(Name='API50 manual'),new Account(Name='API50 default')};
  insert accounts;
  System.assert(false, 'API50CAUSE|' + JSON.serialize(new List<String>{
   shareReason(accounts[0].Id, recipients.Id, 'Capture__c'),
   shareReason(accounts[1].Id, recipients.Id, 'Manual'),
   shareReason(accounts[2].Id, recipients.Id, null)}));
 }
}
