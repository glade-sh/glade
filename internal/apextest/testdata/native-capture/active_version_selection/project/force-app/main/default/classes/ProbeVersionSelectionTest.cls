@IsTest
private class ProbeVersionSelectionTest {
    private class ObservationException extends Exception {}

    private static String snapshot(Id oldId, Id newId) {
        List<ProbeVersion__c> listed = [
            SELECT PayloadId__c, Sequence__c FROM ProbeVersion__c
            WHERE Active__c = true ORDER BY CreatedDate DESC
        ];
        List<String> seqs = new List<String>();
        for (ProbeVersion__c row : listed) {
            seqs.add(String.valueOf(row.Sequence__c.intValue()));
        }
        ProbeVersion__c choice = [
            SELECT PayloadId__c FROM ProbeVersion__c WHERE Active__c = true
            ORDER BY CreatedDate DESC, Sequence__c DESC LIMIT 1
        ];
        Id payloadId = Id.valueOf(choice.PayloadId__c);
        String selected = payloadId == oldId ? 'old' : (payloadId == newId ? 'new' : 'other');
        ContentVersion payload = [SELECT VersionData FROM ContentVersion WHERE Id = :payloadId];
        ProbeVersion__c control = [
            SELECT Sequence__c FROM ProbeVersion__c ORDER BY CreatedDate DESC LIMIT 1
        ];
        return String.join(seqs, ',') + '/' + selected + '/' +
            payload.VersionData.toString() + '/' + control.Sequence__c.intValue();
    }

    private static String measure(Boolean reverseOrder) {
        ContentVersion oldPayload = new ContentVersion(
            Title='First', PathOnClient='first.txt', VersionData=Blob.valueOf('first'));
        ContentVersion newPayload = new ContentVersion(
            Title='Second', PathOnClient='second.txt', VersionData=Blob.valueOf('second'));
        insert new List<ContentVersion>{oldPayload, newPayload};
        ProbeVersion__c first = new ProbeVersion__c(
            Name='First active', Active__c=true, Sequence__c=1, PayloadId__c=oldPayload.Id);
        ProbeVersion__c second = new ProbeVersion__c(
            Name='Second active', Active__c=true, Sequence__c=2, PayloadId__c=newPayload.Id);
        ProbeVersion__c inactive = new ProbeVersion__c(
            Name='Inactive', Active__c=false, Sequence__c=3, PayloadId__c=oldPayload.Id);
        if (reverseOrder) {
            insert new List<ProbeVersion__c>{second, first, inactive};
        } else {
            insert new List<ProbeVersion__c>{first, second, inactive};
        }
        Datetime tied = Datetime.newInstanceGmt(2024, 2, 1, 0, 0, 0);
        Test.setCreatedDate(first.Id, tied);
        Test.setCreatedDate(second.Id, tied);
        Test.setCreatedDate(inactive.Id, tied.addDays(1));
        List<String> stages = new List<String>();
        stages.add(snapshot(oldPayload.Id, newPayload.Id));
        Test.setCreatedDate(second.Id, tied.addDays(-1));
        stages.add(snapshot(oldPayload.Id, newPayload.Id));
        first.Active__c = false;
        update first;
        stages.add(snapshot(oldPayload.Id, newPayload.Id));
        return String.join(stages, '|');
    }

    @IsTest static void forwardRows() {
        throw new ObservationException('OBS=' + measure(false) + '=END');
    }

    @IsTest static void reverseRows() {
        throw new ObservationException('OBS=' + measure(true) + '=END');
    }

    @IsTest static void effectiveCutoff() {
        throw new ObservationException('OBS=' + ProbeVersionCutoff.measure() + '=END');
    }
}
