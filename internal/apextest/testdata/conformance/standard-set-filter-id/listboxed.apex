Account row = new Account(Name='StandardSet Native Caller List');
insert row;
ApexPages.StandardSetController sc = new ApexPages.StandardSetController(new List<Account>{row});
String original = row.Id;
Id filter = Id.valueOf(original.substring(0, 15));
String outcome = 'returned';
try {
    sc.setFilterId(filter);
} catch (Exception e) {
    outcome = e.getTypeName() + ': ' + e.getMessage();
}
String got = sc.getFilterId();
String state = got == null ? 'null' : (got.length() == 18 && got.compareTo(original) == 0 ? 'canonical' : 'different');
System.assert(false, 'R3G1=' + outcome + ' / ' + state);
