@IsTest private class VersionProbe80883fe2cda2 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> values=new List<SObject>();values.addAll(new List<Lead>{new Lead(LastName='Synthetic',Company='Synthetic')});payload.put('assertionMethod','isNotInstanceOfType');Assert.isNotInstanceOfType(values,List<Lead>.class);payload.put('assertionPassed',true);}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D07N|'+JSON.serialize(payload));
    }
}
