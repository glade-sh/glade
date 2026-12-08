List<String> results = new List<String>();
Account seed = new Account(Name='Before', Phone='555-0100', Industry='Energy');
insert seed;
Account item = [SELECT Id, Name, Phone FROM Account WHERE Id = :seed.Id];

results.add('before');
results.add(item.Phone);
try {
    results.add('industry=' + item.Industry);
} catch (SObjectException e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}
item.Name = 'After';
update item;
results.add('after');
results.add(item.Phone);
try {
    results.add('industry=' + item.Industry);
} catch (SObjectException e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}
Account again = [SELECT Id, Name, Phone FROM Account WHERE Id = :seed.Id];
results.add('old_after_requery');
results.add(item.Phone);
try {
    results.add('industry=' + item.Industry);
} catch (SObjectException e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}
item = again;
results.add('fresh');
results.add(item.Phone);
try {
    results.add('industry=' + item.Industry);
} catch (SObjectException e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}

System.assert(false, 'OBS|' + String.join(results, '|'));
