@IsTest private class VersionProbeddd9d8dde56b {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<Object> items=new List<Object>{'one','two'};List<String> converted=(List<String>)items;payload.put('size',converted.size());}catch(Exception e){payload.put('exceptionType',e.getTypeName());payload.put('exceptionMessage',e.getMessage());}String captureJson=JSON.serialize(payload);System.assert(false,'C135C_RESULT|DIRECT_LISTOBJ_TO_LISTSTRING|'+captureJson);
    }
}
