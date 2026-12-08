List<SObject> rows = new List<SObject>{Schema.getGlobalDescribe().get('ChatterExtension').newSObject()};
for(Integer i=0;i<201;i++) { rows.add(new Account(Name='Review batch '+i)); }
rows.add(new Contact(LastName='Review last'));
Integer d = Limits.getDmlStatements();
Integer n = Limits.getDmlRows();
String outcome;
try {
   List<Database.SaveResult> saved = Database.insert(rows,false);
   outcome = ReviewBatch.obs(saved,rows);
} catch(Exception e) {
   outcome = 'threw='+e.getTypeName()+'|message='+e.getMessage()+'|before='+ReviewBatch.befores+'|after='+ReviewBatch.afters;
}
System.assert(false,'OBS|'+outcome+'|phases='+PhaseTape.phases+'|statements='+(Limits.getDmlStatements()-d)+'|rows='+(Limits.getDmlRows()-n));
