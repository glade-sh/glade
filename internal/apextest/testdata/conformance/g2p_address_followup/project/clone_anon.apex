Savepoint scope = Database.setSavepoint();
Account a = new Account(Name = 'G2P clone control'); insert a;
Schema.Location p = new Schema.Location(Name = 'G2P clone parent'); insert p;
Schema.Address b = new Schema.Address(ParentId = p.Id, Street = 'G2P clone'); insert b;
List<SObject> sources = new List<SObject>{a, [SELECT Id, Name FROM Account WHERE Id = :a.Id], b, [SELECT Id, Street FROM Address WHERE Id = :b.Id]};
List<String> out = new List<String>();
for (SObject original : sources) {
    for (Boolean keep : new List<Boolean>{false, true}) {
        SObject c = original.clone(keep, true, false, false);
        out.add(c.isClone() + ',' + (c.getCloneSourceId() == null) + ',' + (c.getCloneSourceId() == original.Id));
    }
}
Database.rollback(scope);
System.debug('OBS|' + String.join(out, ';'));
