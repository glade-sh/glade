@IsTest private class LookupRequired {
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


 @IsTest static void runRequired() {
  Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
  for (String name : new List<String>{'AlternativePaymentMethod','CardPaymentMethod','DigitalWallet','Payment','PaymentAuthorization','PaymentAuthAdjustment','Refund'}) {
   Schema.SObjectType typ=types.get(name);
   if(typ==null){System.debug('REQ/'+name+'/missing');continue;}
   for(String mode:new List<String>{'empty','defaulted','modeOnly','statusOnly'}){
    SObject item=typ.newSObject(null,mode=='defaulted');
    if(mode=='modeOnly')item.put('ProcessingMode','External');
    if(mode=='statusOnly')item.put('Status',name.endsWith('Method')||name=='DigitalWallet'?'Active':'Draft');
    System.debug('REQ/'+name+'/'+mode+'/'+JSON.serialize(setupInsert058(item)));
   }
  }
 }
}