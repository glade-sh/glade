@IsTest private class VersionProbe2853d72bdf87 {
    @IsTest static void probe() {
Map<String,Object> observed=new Map<String,Object>(); try {Flow.Interview interview=new Flow.Interview.CedarScalarZero(new Map<String,Object>()); interview.start(); Object value=interview.getVariableValue('Result'); observed.put('value',value); } catch(Exception e) { observed.put('exception',e.getTypeName()); observed.put('message',e.getMessage()); } System.assert(false,'CEDAR|zero_typed|'+JSON.serialize(observed));

    }
}
