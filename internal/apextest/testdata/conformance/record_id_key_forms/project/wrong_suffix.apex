List<String> results = new List<String>();
Account a = new Account(Name='Synthetic Id');
insert a;
Id full = a.Id;
String fifteen = String.valueOf(full).substring(0, 15);
Id shortKey = (Id)fifteen;
String suffix = String.valueOf(full).endsWith('AAA') ? '555' : 'AAA';
String wrong = fifteen + suffix;
try {
    Id changed = (Id)wrong;
    results.add('id=' + (changed == full));
    results.add('idString=' + (full == wrong));
    results.add('set=' + new Set<Id>{full,changed}.size());
    results.add('map=' + new Map<Id,String>{full => 'found'}.get(changed));
    results.add('list=' + new List<Id>{full}.contains(changed));
} catch (Exception e) {
    results.add(e.getTypeName());
}
System.assert(false, 'OBS|' + String.join(results, '|'));
