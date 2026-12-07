public with sharing class ProbeVisibility {
 public static List<Contact> find(Id accountId) {
  return [SELECT Id, OwnerId FROM Contact WHERE AccountId=:accountId];
 }
 public static List<Account> parents(Set<Id> ids) {
  return [SELECT Id FROM Account WHERE Id IN :ids];
 }
 public static List<UserRecordAccess> access(Id uid, Set<Id> ids) {
  return [SELECT RecordId, HasReadAccess, HasEditAccess, HasDeleteAccess,
   HasTransferAccess, HasAllAccess, MaxAccessLevel FROM UserRecordAccess
   WHERE UserId=:uid AND RecordId IN :ids];
 }
}
