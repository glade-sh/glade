@RestResource(urlMapping='/crossvisibility62/*')
global with sharing class CrossFlow62 {
    @AuraEnabled
    @HttpGet
    global static List<Integer> counts() {
        return new List<Integer>{
            [SELECT COUNT() FROM Account WHERE Name = 'Gate Visible Parent'],
            [SELECT COUNT() FROM Contact WHERE LastName = 'Gate Visible Child'],
            [SELECT COUNT() FROM Account WHERE Name = 'Gate Hidden Parent'],
            [SELECT COUNT() FROM Contact WHERE LastName = 'Gate Hidden Child']
        };
    }
    @HttpPost
    global static List<Boolean> readFlow() {
        Map<String,Object> payload=(Map<String,Object>)JSON.deserializeUntyped(RestContext.request.requestBody.toString());
        String kind=(String)payload.get('kind');
        List<Object> targets=(List<Object>)payload.get('targets');
        List<Boolean> result = new List<Boolean>();
        for (Object target : targets) {
            Flow.Interview interview = Flow.Interview.createInterview('Visible' + kind + (String)payload.get('version'), new Map<String,Object>{'targetId'=>target});
            interview.start();
            result.add(interview.getVariableValue('outcome') != null);
        }
        return result;
    }
}