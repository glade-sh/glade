@IsTest private class VersionProbec1627f7744bc {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> values=new List<Lead>{new Lead(LastName='Synthetic',Company='Synthetic')};payload.put('assertionMethod','isInstanceOfType');Assert.isInstanceOfType(values,List<Lead>.class);payload.put('assertionPassed',true);}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D04I|'+JSON.serialize(payload));
    }
}
