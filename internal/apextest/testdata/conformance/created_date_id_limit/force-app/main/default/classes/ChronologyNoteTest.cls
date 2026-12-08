@IsTest private class ChronologyNoteTest {
    private static Datetime sameDate() {
        return Datetime.newInstanceGmt(2004, 1, 2, 3, 4, 5);
    }

    @TestSetup static void seed() {
        Chronology_Note__c seedNote = new Chronology_Note__c(Name='Seed');
        insert seedNote;
        Test.setCreatedDate(seedNote.Id, sameDate());
    }

    @IsTest static void compareTies() {
        List<Chronology_Note__c> methodNotes = new List<Chronology_Note__c>{
            new Chronology_Note__c(Name='First'), new Chronology_Note__c(Name='Second')
        };
        insert methodNotes;
        for (Chronology_Note__c note : methodNotes) {
            Test.setCreatedDate(note.Id, sameDate());
        }

        List<Chronology_Note__c> audit = [SELECT Id, CreatedDate FROM Chronology_Note__c ORDER BY Id];
        Id selected = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC LIMIT 1].Id;
        Id low = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC, Id ASC LIMIT 1].Id;
        Id high = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC, Id DESC LIMIT 1].Id;
        System.assertEquals(3, audit.size());
        System.assertEquals(sameDate(), audit[0].CreatedDate);
        System.assertEquals(sameDate(), audit[1].CreatedDate);
        System.assertEquals(sameDate(), audit[2].CreatedDate);
        System.assertEquals(audit[0].Id, low);
        System.assertEquals(audit[2].Id, high);
        String equalWinner = selected == low ? 'low' : selected == high ? 'high' : 'middle';

        Test.setCreatedDate(high, sameDate().addSeconds(-1));
        List<Chronology_Note__c> afterDates = [SELECT Id, CreatedDate FROM Chronology_Note__c ORDER BY Id];
        Id remaining = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC LIMIT 1].Id;
        Id remainingLow = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC, Id ASC LIMIT 1].Id;
        Id remainingHigh = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC, Id DESC LIMIT 1].Id;
        System.assertEquals(sameDate(), afterDates[0].CreatedDate);
        System.assertEquals(sameDate(), afterDates[1].CreatedDate);
        System.assertEquals(sameDate().addSeconds(-1), afterDates[2].CreatedDate);
        System.assertEquals(audit[0].Id, remainingLow);
        System.assertEquals(audit[1].Id, remainingHigh);
        String remainingWinner = remaining == remainingLow ? 'low' : remaining == remainingHigh ? 'high' : 'older';
        System.assert(false, 'ORDER_OBSERVATION|three=' + equalWinner + '|two=' + remainingWinner);
    }
}
