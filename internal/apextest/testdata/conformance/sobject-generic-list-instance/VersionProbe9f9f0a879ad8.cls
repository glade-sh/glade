@IsTest private class VersionProbe9f9f0a879ad8 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> values=new List<SObject>();values.addAll(new List<Lead>{new Lead(LastName='Synthetic',Company='Synthetic')});payload.put('leadInstance',values instanceof List<Lead>);payload.put('caseInstance',values instanceof List<Case>);payload.put('isNull',values==null);payload.put('size',values==null?null:values.size());}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|D07B|'+JSON.serialize(payload));
    }
}
