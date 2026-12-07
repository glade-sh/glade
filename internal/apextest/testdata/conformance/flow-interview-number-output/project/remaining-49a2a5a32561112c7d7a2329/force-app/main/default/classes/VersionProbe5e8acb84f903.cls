@IsTest private class VersionProbe5e8acb84f903 {
    @IsTest static void probe() {
Map<String,Object> observed=new Map<String,Object>(); try {Flow.Interview interview=Flow.Interview.createInterview('CedarScalarZero',new Map<String,Object>()); interview.start(); Object value=interview.getVariableValue('Result'); observed.put('value',value); } catch(Exception e) { observed.put('exception',e.getTypeName()); observed.put('message',e.getMessage()); } System.assert(false,'CEDAR|zero_direct|'+JSON.serialize(observed));

    }
}
