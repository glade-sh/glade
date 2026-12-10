WorkOrder original = new WorkOrder(Subject='Stored prefix control');
insert original;
String full = String.valueOf(original.Id);
String suffix = full.endsWith('AAA') ? 'AAB' : 'AAA';
String alternate = full.left(15) + suffix;
WorkOrder contender = new WorkOrder(Id=alternate, Subject='Stored prefix contender');
Database.SaveResult attempt = Database.insert(contender, false);
Integer stored = [SELECT count() FROM WorkOrder WHERE Subject IN ('Stored prefix control','Stored prefix contender')];
r = 'second=' + (attempt.isSuccess() ? 'saved' : String.valueOf(attempt.getErrors()[0].getStatusCode())) + '|stored=' + stored;
