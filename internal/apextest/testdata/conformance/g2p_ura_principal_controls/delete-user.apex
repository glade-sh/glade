SObject dormant = [SELECT Id FROM User WHERE LastName='OrioleDormantPrincipal' AND IsActive=false LIMIT 1];
String observation;
try {
    Database.DeleteResult deletion = Database.delete(dormant, false);
    observation = deletion.isSuccess() ? 'deleted' : String.valueOf(deletion.getErrors()[0].getStatusCode());
} catch (Exception ex) {
    observation = ex.getTypeName()+': '+ex.getMessage();
}
System.assert(false, 'ORIOLE|' + observation);
