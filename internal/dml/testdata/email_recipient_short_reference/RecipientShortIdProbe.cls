public class RecipientShortIdProbe {
    public static String observe() {
        Contact recipient = new Contact(LastName='Recipient', Email='one@example.invalid');
        Contact other = new Contact(LastName='Other', Email='two@example.invalid');
        insert new List<Contact>{recipient, other};
        String full = String.valueOf(recipient.Id);
        String shortId = full.left(15);
        Id ref = Id.valueOf(shortId);
        String alternate = shortId + (full.endsWith('AAA') ? 'AAB' : 'AAA');
        Database.SaveResult seeded = Database.insert(new Contact(Id=alternate, LastName='Collision', Email=other.Email), false);
        EmailMessage msg = new EmailMessage(Subject='Two recipients', FromAddress='sender@example.invalid',
            ToAddress=recipient.Email+';'+other.Email, Status='3', MessageDate=Datetime.now());
        insert msg;
        Map<String,Id> original = new Map<String,Id>();
        for (EmailMessageRelation r : [SELECT Id, RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:msg.Id AND RelationType='ToAddress']) {
            original.put(r.RelationAddress, r.Id);
        }
        Id missing = Id.valueOf(shortId.left(9) + 'ZZZZZZ');
        Integer existing = [SELECT count() FROM Contact WHERE Id=:missing];
        Database.UpsertResult missingResult = Database.upsert(new EmailMessageRelation(EmailMessageId=msg.Id, RelationType='ToAddress', RelationId=missing), false);
        Database.UpsertResult result = Database.upsert(new EmailMessageRelation(EmailMessageId=msg.Id, RelationType='ToAddress', RelationId=ref), false);
        Boolean linked = false, replaced = false, untouched = false;
        for (EmailMessageRelation r : [SELECT Id, RelationId, RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:msg.Id AND RelationType='ToAddress']) {
            if (r.RelationAddress == recipient.Email && r.Id == result.getId()) {
                linked = r.RelationId == recipient.Id;
                replaced = r.Id != original.get(recipient.Email);
            }
            if (r.RelationAddress == other.Email) untouched = r.Id == original.get(other.Email) && r.RelationId == null;
        }
        return 'expanded=' + String.valueOf(ref).equals(full) +
            '|seed=' + seeded.getErrors()[0].getStatusCode() +
            '|absent=' + (existing == 0) + '|missing=' + missingResult.getErrors()[0].getStatusCode() +
            '|original=' + original.size() + '|linked=' + linked + '|replaced=' + replaced + '|untouched=' + untouched;
    }
}
