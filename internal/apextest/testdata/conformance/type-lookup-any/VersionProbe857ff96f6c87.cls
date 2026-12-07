@IsTest private class VersionProbe857ff96f6c87 {
    @IsTest static void probe() {
Map<String,Object> payload=new Map<String,Object>{'exceptionType'=>null,'exceptionMessage'=>null};try{Type reflected=Type.forName('ANY');payload.put('reflectedNull',reflected==null);payload.put('reflectedName',reflected==null?null:reflected.getName());}catch(Exception e){payload.put('exceptionType',e.getTypeName());payload.put('exceptionMessage',e.getMessage());}String captureJson=JSON.serialize(payload);System.assert(false,'C135C_RESULT|TYPE_ANY|'+captureJson);
    }
}
