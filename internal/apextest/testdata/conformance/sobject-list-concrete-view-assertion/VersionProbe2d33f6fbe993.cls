@IsTest private class VersionProbe2d33f6fbe993 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> values=new List<Lead>();payload.put('assertionMethod','isInstanceOfType');Assert.isInstanceOfType(values,List<Lead>.class);payload.put('assertionPassed',true);}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D01I|'+JSON.serialize(payload));
    }
}
