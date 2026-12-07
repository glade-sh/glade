@RestResource(urlMapping='/sample-intake')
global with sharing class SampleIntake {
    @HttpPost
    global static void accept() {
        RestRequest req = RestContext.request;
        String raw = req.requestBody.toString();
        System.debug('SAMPLE|request|' + req.httpMethod + '|' + req.requestURI + '|' + raw);
        if (!intakeEnabled()) {
            respond(403, 'intake-gate');
            return;
        }
        SampleIntake__c intake = new SampleIntake__c(Name='Sample', Raw__c=raw);
        Database.SaveResult saved = Database.insert(intake, false);
        System.debug('SAMPLE|intake-save|' + summarize(saved));
        if (!saved.isSuccess()) {
            respond(422, 'intake-error');
            return;
        }
        System.enqueueJob(new Worker(intake.Id));
        respond(202, 'queued');
    }

    private static void respond(Integer status, String body) {
        RestContext.response.statusCode = status;
        RestContext.response.responseBody = Blob.valueOf(body);
        System.debug('SAMPLE|response|' + status + '|' + body);
    }

    @TestVisible
    private static Boolean intakeEnabled() {
        Boolean createObject = SampleIntake__c.SObjectType.getDescribe().isCreateable();
        Boolean createName = SampleIntake__c.Name.getDescribe().isCreateable();
        Boolean createRaw = SampleIntake__c.Raw__c.getDescribe().isCreateable();
        Boolean readObject = SampleIntake__c.SObjectType.getDescribe().isAccessible();
        Boolean readRaw = SampleIntake__c.Raw__c.getDescribe().isAccessible();
        System.debug('SAMPLE|features-intake|createObject=' + createObject + '|createName=' + createName
            + '|createRaw=' + createRaw + '|readObject=' + readObject + '|readRaw=' + readRaw);
        return createObject && createName && createRaw && readObject && readRaw;
    }

    @TestVisible
    private static Boolean outputEnabled() {
        Boolean createObject = Account.SObjectType.getDescribe().isCreateable();
        Boolean createName = Account.Name.getDescribe().isCreateable();
        Boolean createKey = Account.ImportKey__c.getDescribe().isCreateable();
        Boolean readObject = Account.SObjectType.getDescribe().isAccessible();
        Boolean readKey = Account.ImportKey__c.getDescribe().isAccessible();
        System.debug('SAMPLE|features-output|createObject=' + createObject + '|createName=' + createName
            + '|createKey=' + createKey + '|readObject=' + readObject + '|readKey=' + readKey);
        return createObject && createName && createKey && readObject && readKey;
    }

    private class Worker implements Queueable {
        private Id intakeId;

        private Worker(Id recordId) {
            intakeId = recordId;
        }

        public void execute(QueueableContext context) {
            process(intakeId);
        }
    }

    @TestVisible
    private static void process(Id intakeId) {
        SampleIntake__c intake = [SELECT Id, Raw__c FROM SampleIntake__c WHERE Id=:intakeId];
        Map<String,Object> payload = (Map<String,Object>)JSON.deserializeUntyped(intake.Raw__c);
        String key = (String)payload.get('key');
        intake.DecodedKey__c = key;
        System.debug('SAMPLE|decoded|' + key);
        if (outputEnabled()) {
            Database.SaveResult output = Database.insert(
                new Account(Name=(String)payload.get('title'), ImportKey__c=key), false);
            intake.OutputResult__c = summarize(output);
            intake.WorkerResult__c = output.isSuccess() ? 'written' : 'write-error';
        } else {
            intake.WorkerResult__c = 'output-gate';
            intake.OutputResult__c = 'unattempted';
        }
        System.debug('SAMPLE|output-save|' + intake.OutputResult__c);
        System.debug('SAMPLE|worker|' + intake.WorkerResult__c);
        Database.SaveResult observed = Database.update(intake, false);
        System.debug('SAMPLE|diagnostic-save|' + summarize(observed));
    }

    @TestVisible
    private static String summarize(Database.SaveResult result) {
        List<String> codes = new List<String>();
        for (Database.Error err : result.getErrors()) {
            codes.add(String.valueOf(err.getStatusCode()));
        }
        return 'success=' + result.isSuccess() + ',errors=' + codes.size() + ',codes=' + String.join(codes, ',');
    }
}
