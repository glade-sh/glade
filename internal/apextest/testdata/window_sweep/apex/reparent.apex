RpMaster__c m1 = new RpMaster__c(Name='m1');
RpMaster__c m2 = new RpMaster__c(Name='m2');
insert new List<RpMaster__c>{m1, m2};
RpChild__c c = new RpChild__c(Name='c', Master__c=m1.Id);
insert c;
try {
  SObject x = new RpChild__c();
  x.put('Master__c', m2.Id);
  x.put('Id', c.Id);
  update x;
  observed = 'RP1 ok parent=' + ([SELECT Master__c FROM RpChild__c WHERE Id=:c.Id][0].Master__c == m1.Id ? 'm1' : 'm2');
} catch (Exception e) {
  String m = String.valueOf(e.getMessage());
  m = m == null ? 'null' : m.replaceAll('id [a-zA-Z0-9]{15,18}', 'id ID').replaceAll('\\s+', ' ').trim();
  observed = 'RP1 ' + e.getTypeName() + '|' + m;
}
