Account a = new Account(Name='Shared Review');
List<SObject> rows = new List<SObject>{a,new Contact(LastName='Middle Review'),a};
Integer d = Limits.getDmlStatements();
Integer n = Limits.getDmlRows();
String outcome;
try {
   List<Database.SaveResult> saved = Database.insert(rows,false);
   outcome = ReviewBatch.obs(saved,rows);
} catch(Exception e) {
   outcome = 'threw='+e.getTypeName()+'|message='+e.getMessage()+'|before='+ReviewBatch.befores+'|after='+ReviewBatch.afters;
}
System.assert(false,'OBS|'+outcome+'|statements='+(Limits.getDmlStatements()-d)+'|rows='+(Limits.getDmlRows()-n));
