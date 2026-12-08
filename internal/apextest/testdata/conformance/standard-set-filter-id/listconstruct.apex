Account row = new Account(Name='StandardSet Native Caller List');
insert row;
String outcome = 'constructed';
try {
    ApexPages.StandardSetController sc = new ApexPages.StandardSetController(new List<Account>{row});
} catch (Exception e) {
    outcome = 'caught ' + e.getTypeName();
}
System.assert(false, 'R3G1=' + outcome);
