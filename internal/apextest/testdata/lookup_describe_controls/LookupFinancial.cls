@IsTest private class LookupFinancial {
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


 @IsTest static void runPayment() {
  Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
  Account parent=new Account(Name='Reference control');insert parent;
  PaymentAuthorization auth=new PaymentAuthorization(Amount=10,Status='Draft',ProcessingMode='External');insert auth;
  for (String name : new List<String>{'Payment','PaymentAuthorization','PaymentAuthAdjustment','Refund'}) {
   Schema.SObjectType typ = types.get(name);
   if (typ==null){System.debug('PAY/'+name+'/missing');continue;}
   for(String mode:new List<String>{'default','Salesforce','External'}){
    SObject item=typ.newSObject(null,true);
    String result;
    try{
     item.put('Amount',10);item.put('Status','Draft');item.put('AccountId',parent.Id);
     if(name=='Payment'){item.put('Type','Sale');}
     if(name=='Refund'){item.put('Type','Referenced');}
     if(name=='PaymentAuthAdjustment'){item.put('Type','Reversal');item.put('PaymentAuthorizationId',auth.Id);}
     if(mode!='default')item.put('ProcessingMode',mode);
     result=setupInsert058(item);
    }catch(Exception e){result=e.getTypeName()+'/'+e.getMessage();}
    System.debug('PAY/'+name+'/'+mode+'/'+JSON.serialize(result));
   }
  }
 }
}