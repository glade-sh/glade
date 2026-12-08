@IsTest private class LookupModes {
    static String setupInsert058(SObject row) {
        try {
            Database.SaveResult result = Database.insert(row, false);
            if (result.isSuccess()) return 'inserted';
            Database.Error failure = result.getErrors()[0];
            return String.valueOf(failure.getStatusCode()) + '/' + failure.getMessage() + '/' + String.join(failure.getFields(), ',');
        } catch (Exception e) {
            return e.getTypeName() + '/' + e.getMessage();
        }
    }


 @IsTest static void runSetupModes() {
  Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
  Account parent = new Account(Name='Control'); insert parent;
  for (String name : new List<String>{'AlternativePaymentMethod','CardPaymentMethod','DigitalWallet','Announcement'}) {
   Schema.SObjectType typ = types.get(name);
   if (typ == null) continue;
   for (Boolean defaults : new List<Boolean>{false,true}) {
    SObject item = typ.newSObject(null,defaults);
    String state;
    if (name == 'Announcement') {
      state=JSON.serialize(new List<Object>{item.get('IsArchived'),item.get('SendEmails')});
    } else {
      item.put('AccountId',parent.Id);item.put('Status','Active');
      try {state=JSON.serialize(item.get('ProcessingMode'));} catch(Exception e){state=e.getTypeName();}
    }
    System.debug('MODE/'+name+'/'+defaults+'/'+state+'/'+JSON.serialize(setupInsert058(item)));
   }
   if (name == 'AlternativePaymentMethod') {
     SObject item = typ.newSObject(null,true);item.put('AccountId',parent.Id);item.put('Status','Active');item.put('ProcessingMode','External');
     System.debug('EXTERNAL/'+JSON.serialize(setupInsert058(item)));
   }
  }
 }
}
