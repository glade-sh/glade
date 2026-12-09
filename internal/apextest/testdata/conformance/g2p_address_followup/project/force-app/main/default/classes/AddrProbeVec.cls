public class AddrProbeVec {
  public static String run() {
Savepoint cleanup = Database.setSavepoint();
List<String> out = new List<String>();

        List<Schema.Location> locations = new List<Schema.Location>();
        for (Integer i = 0; i < 3; i++) { locations.add(new Schema.Location(Name = 'G2P ' + i)); }
        insert locations;
        Schema.SObjectType addressType = Schema.getGlobalDescribe().get('Address');
        List<SObject> addresses = new List<SObject>();
        for (Integer i = 1; i < 3; i++) {
            SObject address = addressType.newSObject();
            address.put('ParentId', locations[i].Id);
            address.put('Street', 'G2P ' + i);
            addresses.add(address);
        }
        insert addresses;
        locations[1].VisitorAddressId = addresses[0].Id;
        locations[2].VisitorAddressId = addresses[1].Id;
        update locations;
        Set<Id> ids = new Map<Id, Schema.Location>(locations).keySet();
        List<Id> parents = new List<Id>{addresses[0].Id, addresses[1].Id};
        parents.sort();
        List<String> observations = new List<String>();
        for (String tail : new List<String>{'ASC', 'DESC', 'DESC NULLS LAST', 'NULLS FIRST', 'NULLS LAST'}) {
            String ordered = '';
            for (Schema.Location loc : Database.query('SELECT Id, VisitorAddressId FROM Location WHERE Id IN :ids ORDER BY VisitorAddressId ' + tail)) {
                ordered += loc.VisitorAddressId == null ? 'N' : loc.VisitorAddressId == parents[0] ? 'L' : 'H';
            }
            observations.add(ordered);
        }
        out.add('vec=' + String.join(observations, ','));
        List<String> streets = new List<String>();
        for (Schema.Address a : [SELECT Street FROM Address WHERE ParentId IN :ids ORDER BY Street]) { streets.add(a.Street); }
        out.add('persisted=' + String.join(streets, '|'));

try { addresses[0].put('Missing__c', 'x'); out.add('invalid=accepted'); } catch (Exception e) { out.add('invalid=' + e.getTypeName()); }

Database.rollback(cleanup);
return String.join(out, ';');
  }
}
