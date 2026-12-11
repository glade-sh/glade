Account parent = new Account(Name='WRestPrefixParent');
insert parent;
List<Account> accounts = new List<Account>();
List<Contact> contacts = new List<Contact>();
for (Integer i = 0; i < 211; i++) {
    String suffix = String.valueOf(Math.mod(i*73, 211)).leftPad(3,'0');
    accounts.add(new Account(Name='Qzr' + suffix, ParentId=parent.Id, Phone='555-0100'));
    contacts.add(new Contact(LastName='Qzr' + suffix, AccountId=parent.Id));
}
insert accounts;
insert contacts;
