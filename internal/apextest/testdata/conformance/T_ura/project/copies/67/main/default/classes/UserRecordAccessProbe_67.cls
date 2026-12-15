@IsTest private without sharing class UserRecordAccessProbe_67 {
  static String run(String soql) {
    try { List<SObject> r = Database.query(soql); return 'ok rows=' + r.size(); }
    catch (Exception e) { return 'error: ' + e.getMessage(); }
  }
  @IsTest static void uraDirect() {
    Account a = new Account(Name = 'capture ura');
    insert a;
    String uid = UserInfo.getUserId();
    String rid = a.Id;
    List<String> o = new List<String>();
    o.add('accept:' + run('SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = \'' + uid + '\' AND RecordId = \'' + rid + '\''));
    o.add('nullUser:' + run('SELECT RecordId FROM UserRecordAccess WHERE UserId = null AND RecordId = \'' + rid + '\''));
    o.add('nullRecord:' + run('SELECT RecordId FROM UserRecordAccess WHERE UserId = \'' + uid + '\' AND RecordId = null'));
    o.add('badId:' + run('SELECT RecordId FROM UserRecordAccess WHERE UserId = \'' + uid + '\' AND RecordId = \'notanid\''));
    o.add('numeric:' + run('SELECT RecordId FROM UserRecordAccess WHERE UserId = \'' + uid + '\' AND RecordId = 1'));
    o.add('wrongOp:' + run('SELECT RecordId FROM UserRecordAccess WHERE UserId = \'' + uid + '\' AND RecordId LIKE \'001%\''));
    System.assert(false, 'CAPURA|' + JSON.serialize(o));
  }
}
