List<Account> seed = new List<Account>();
for (Integer i = 0; i < 90; i++) { seed.add(new Account(Name = 'L' + i, Site = 'site ' + i)); }
insert seed;
seed.clear();
// The iterator of a locator loads its records with the first hasNext or next.
Database.QueryLocatorIterator asked = Database.getQueryLocator('SELECT Id, Name, Site, Phone, Fax FROM Account').iterator();
Boolean more = asked.hasNext();
Integer count = 0;
while (asked.hasNext()) { SObject row = asked.next(); count++; }
Iterator<SObject> taken = Database.getQueryLocator('SELECT Id, Name, Site, Phone, Fax FROM Account').iterator();
SObject first = taken.next();
count++;
List<Database.QueryLocatorIterator> held = new List<Database.QueryLocatorIterator>();
for (Integer i = 0; i < 6; i++) {
    held.add(Database.getQueryLocator('SELECT Id, Name, Site FROM Account').iterator());
    more = held[i].hasNext();
    first = held[i].next();
}
