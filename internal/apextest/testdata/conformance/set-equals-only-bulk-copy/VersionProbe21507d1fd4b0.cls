@IsTest private class VersionProbe21507d1fd4b0 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{payload.put('labels',new List<String>{'addAllSize','copySize','freshContains','freshRemove','afterRemove'});payload.put('value',BulkSetProjection.observe());}catch(Exception issue){payload.put('exceptionType',issue.getTypeName());payload.put('exceptionMessage',issue.getMessage());}System.assert(false,'NATIVE_RESULT|B16|'+JSON.serialize(payload));
    }
}
