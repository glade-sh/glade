Contact rejected = new Contact(LastName='R4g1 Bad');
Contact good = new Contact(LastName='R4g1 Good');
insert new List<Contact>{rejected, good};
rejected.LastName = null;
Database.SaveResult scalar = Database.update(rejected, false);
good.LastName = 'R4g1 Changed';
List<Database.SaveResult> listResult = Database.update(new List<Contact>{rejected, good}, false);
System.debug( 'GLADE_R4G1|' + JSON.serialize(new List<Object>{scalar.isSuccess(), scalar.getId() == null, String.valueOf(scalar.getErrors()[0].getStatusCode()), listResult[0].isSuccess(), listResult[0].getId() == null, String.valueOf(listResult[0].getErrors()[0].getStatusCode()), listResult[1].isSuccess(), listResult[1].getId() == good.Id}));
