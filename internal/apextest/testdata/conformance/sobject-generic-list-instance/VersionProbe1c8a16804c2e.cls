@IsTest private class VersionProbe1c8a16804c2e {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> values=new List<SObject>();values.addAll(new List<Lead>{new Lead(LastName='Synthetic',Company='Synthetic')});payload.put('assertionMethod','isInstanceOfType');Assert.isInstanceOfType(values,List<Lead>.class);payload.put('assertionPassed',true);}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D07I|'+JSON.serialize(payload));
    }
}
