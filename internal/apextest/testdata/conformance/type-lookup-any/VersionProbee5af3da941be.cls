@IsTest private class VersionProbee5af3da941be {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{String element;try{Account ignored=(Account)(Object)new List<Object>{1};payload.put('unexpectedCastAccepted',true);}catch(TypeException error){payload.put('castExceptionType',error.getTypeName());payload.put('castExceptionMessage',error.getMessage());element=error.getMessage().substringBetween('List<','>');}payload.put('element',element);payload.put('stage','reflection');Type reflected=Type.forName(element);payload.put('reflectedNull',reflected==null);payload.put('reflectedName',reflected==null?null:reflected.getName());}catch(Exception e){payload.put('exceptionType',e.getTypeName());payload.put('exceptionMessage',e.getMessage());}String captureJson=JSON.serialize(payload);System.assert(false,'C135C_RESULT|LIST_ANY_REFLECT|'+captureJson);
    }
}
