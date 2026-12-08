Account row = new Account(Name='StandardSet Native Probe');
insert row;
ApexPages.StandardSetController sc = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id, Name FROM Account WHERE Id = :row.Id]));
((Account) sc.getRecords()[0]).Name = 'Changed';
String original = row.Id;
String shortId = original.substring(0, 15);
Id filter = shortId;
String outcome = 'returned';
try {
    sc.setFilterId(filter);
} catch (Exception e) {
    outcome = e.getTypeName() + ': ' + e.getMessage();
}
String state = sc.getFilterId() == null ? 'null' :
    (sc.getFilterId().length() == 18 && sc.getFilterId().compareTo(original) == 0 ? 'canonical' : 'different');
System.assert(false, 'R3G1=' + outcome + ' / ' + state);
