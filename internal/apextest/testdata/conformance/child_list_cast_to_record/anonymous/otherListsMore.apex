ChcRun.stored(2);
String rows = 'ROWS';
rows += '\nnew list of queried: ' + ChcRun.cast1(new List<Contact>([SELECT LastName FROM Contact WHERE LastName = 'c0']));
rows += '\nset of one: ' + ChcRun.cast1(new Set<Contact>{ new Contact(LastName = 'a') });
rows += '\nlist in list: ' + ChcRun.cast1(new List<List<Contact>>{ new List<Contact>{ new Contact(LastName = 'a') } });
rows += '\nrecord: ' + ChcRun.cast1(new Contact(LastName = 'a'));
rows += '\nlist of one null: ' + ChcRun.cast1(new List<Contact>{ null });
rows += '\nfrom JSON: ' + ChcRun.cast1(JSON.deserialize('[{"LastName":"a"}]', List<Contact>.class));
rows += '\nchild list from JSON: ' + ChcRun.cast1(((Account) JSON.deserialize('{"attributes":{"type":"Account"},"Contacts":{"totalSize":1,"done":true,"records":[{"attributes":{"type":"Contact"},"LastName":"a"}]}}', Account.class)).getPopulatedFieldsAsMap().get('Contacts'));
{
    List<Contact> held = new List<Contact>{ new Contact(LastName = 'a'), new Contact(LastName = 'a') };
    held.remove(0);
    rows += '\nmade, cut to one: ' + ChcRun.cast1(held);
}
{
    List<Contact> held = [SELECT LastName FROM Contact ORDER BY LastName];
    held.remove(0);
    rows += '\nqueried, cut to one: ' + ChcRun.cast1(held);
}
{
    List<Contact> held = new List<Contact>{ new Contact(LastName = 'a') };
    held.add(new Contact(LastName = 'z'));
    rows += '\nmade, grown to two: ' + ChcRun.cast1(held);
}
{
    List<Contact> held = [SELECT LastName FROM Contact WHERE LastName = 'c0'];
    held.add(new Contact(LastName = 'z'));
    rows += '\nqueried, grown to two: ' + ChcRun.cast1(held);
}
System.assert(false, rows);
