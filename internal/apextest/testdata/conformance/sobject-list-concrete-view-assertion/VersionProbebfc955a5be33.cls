@IsTest private class VersionProbebfc955a5be33 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{Type listType=List<Lead>.class;List<SObject> values=(List<SObject>)listType.newInstance();payload.put('assertionMethod','isInstanceOfType');Assert.isInstanceOfType(values,List<Lead>.class);payload.put('assertionPassed',true);}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D02I|'+JSON.serialize(payload));
    }
}
