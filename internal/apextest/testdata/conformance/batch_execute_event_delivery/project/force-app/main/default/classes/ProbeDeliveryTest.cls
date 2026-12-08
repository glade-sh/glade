@IsTest
private class ProbeDeliveryTest {
    private class MarkerDTO {
        String marker;
        MarkerDTO(String description) {
            marker = description.trim();
        }
    }

    private static String marker(Id recordId) {
        String description = [SELECT Description FROM Account WHERE Id = :recordId].Description;
        return description == null ? 'absent' : description;
    }

    private static void observe(String mode) {
        Account seed = new Account(Name = 'Synthetic probe');
        insert seed;
        Id recordId = seed.Id;
        System.assertEquals('absent', marker(recordId));
        Test.startTest();
        if (mode == 'batch') {
            Database.executeBatch(new ProbePublishBatch(recordId), 1);
        } else if (mode == 'direct' || mode == 'directEarly') {
            Database.SaveResult sent = EventBus.publish(new ProbeEvent__e(RecordId__c = recordId));
            System.assert(sent.isSuccess());
        } else if (mode == 'handler') {
            ProbeEventSubscriber.mark(new List<ProbeEvent__e>{new ProbeEvent__e(RecordId__c = recordId)});
        }
        String immediate = marker(recordId);
        if (mode == 'directEarly') {
            Test.getEventBus().deliver();
        }
        String beforeStop = marker(recordId);
        Test.stopTest();
        String afterStop = marker(recordId);
        Test.getEventBus().deliver();
        String afterDeliver = marker(recordId);
        String description = [SELECT Description FROM Account WHERE Id = :recordId].Description;
        String dto;
        try {
            dto = new MarkerDTO(description).marker;
        } catch (NullPointerException e) {
            dto = e.getTypeName();
        }
        System.assert(false, 'PROBEROW|' + mode + '|' + UserInfo.getUserType() + '|' +
            immediate + '|' + beforeStop + '|' + afterStop + '|' + afterDeliver + '|' + dto);
    }
    @IsTest static void batchExecute() { observe('batch'); }
    @IsTest static void directPublish() { observe('direct'); }
    @IsTest static void directDelivery() { observe('directEarly'); }
    @IsTest static void directSubscriber() { observe('handler'); }
    @IsTest static void noPublication() { observe('none'); }
}
