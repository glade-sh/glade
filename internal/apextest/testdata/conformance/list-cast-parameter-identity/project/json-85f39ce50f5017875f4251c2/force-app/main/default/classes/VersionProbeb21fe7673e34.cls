@IsTest private class VersionProbeb21fe7673e34 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{List<SObject> input=new List<Opportunity>();payload.put('stage','parameter-hop');payload.putAll(ParameterChain2.probe(input));}catch(Exception e){payload.put('exceptionType',e.getTypeName());payload.put('exceptionMessage',e.getMessage());}String captureJson=JSON.serialize(payload);System.assert(false,'C135C_RESULT|PARAM_SOBJECT_VAR_OPPORTUNITY|'+captureJson);
    }
}
