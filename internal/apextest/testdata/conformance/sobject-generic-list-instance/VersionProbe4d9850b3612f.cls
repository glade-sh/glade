@IsTest private class VersionProbe4d9850b3612f {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> values=new List<SObject>();payload.put('leadInstance',values instanceof List<Lead>);payload.put('caseInstance',values instanceof List<Case>);payload.put('isNull',values==null);payload.put('size',values==null?null:values.size());}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D03B|'+JSON.serialize(payload));
    }
}
