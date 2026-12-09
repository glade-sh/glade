public class AddrProbeOrigins { public static String run() {
Savepoint scope = Database.setSavepoint();
Schema.Location loc = new Schema.Location(Name='G2P field token'); insert loc;
Schema.Address seed = new Schema.Address(ParentId=loc.Id, Street='G2P field'); insert seed;
Schema.Address selected = [SELECT Id, Street FROM Address WHERE Id=:seed.Id];
Schema.Address parsed = (Schema.Address)JSON.deserialize('{"Street":"G2P json"}', Schema.Address.class);
List<String> out = new List<String>();
for (Schema.Address a : new List<Schema.Address>{selected, parsed}) {
    a.put('City', 'by name');
    a.put(Schema.Address.City, 'by token');
    out.add(String.valueOf(a.get('City')) + ',' + String.valueOf(a.get(Schema.Address.City)) + ',' + String.valueOf(a.isSet('City')));
    try { a.put('Latitude', 'bad'); out.add('name accepted'); }
    catch (Exception e) { out.add(e.getTypeName() + ':' + e.getMessage()); }
    try { a.put(Schema.Address.Latitude, 'bad'); out.add('token accepted'); }
    catch (Exception e) { out.add(e.getTypeName() + ':' + e.getMessage()); }
}
update selected;
Schema.Address persisted = [SELECT Id, City FROM Address WHERE Id = :seed.Id];
out.add('persisted=' + persisted.City);
Database.rollback(scope);
return String.join(out, ';');
} }
