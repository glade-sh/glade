public class EmailRelationUpsertProbe {
    public static Map<String,Object> observe(Boolean sameAddress) {
        Contact recipient = new Contact(LastName=(sameAddress ? 'Upsert matching' : 'Upsert distinct'), Email=(sameAddress ? 'recipient@example.invalid' : 'distinct-recipient@example.invalid'));
        insert recipient;
        EmailMessage message = new EmailMessage(Subject='Upsert boundary', FromAddress='sender@example.invalid',
            ToAddress=sameAddress ? recipient.Email : 'other@example.invalid', Status='3', MessageDate=Datetime.newInstance(2026,1,1));
        insert message;
        List<EmailMessageRelation> beforeRows = [SELECT Id FROM EmailMessageRelation WHERE EmailMessageId=:message.Id AND RelationType='ToAddress'];
        Map<String,Object> observation = new Map<String,Object>{'before' => beforeRows.size()};
        EmailMessageRelation relation = new EmailMessageRelation(EmailMessageId=message.Id, RelationId=recipient.Id, RelationType='ToAddress');
        Id resultId;
        try {
            Database.UpsertResult result = Database.upsert(relation, false);
            resultId = result.getId();
            observation.put('success', result.isSuccess());
            observation.put('created', result.isCreated());
            observation.put('reused', beforeRows.size() == 1 && result.getId() == beforeRows[0].Id);
            if (!result.isSuccess()) observation.put('error', String.valueOf(result.getErrors()[0].getStatusCode()));
        } catch (Exception e) {
            observation.put('exception', e.getTypeName());
        }
        List<EmailMessageRelation> afterRows = [SELECT Id, RelationId, RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:message.Id AND RelationType='ToAddress'];
        observation.put('after', afterRows.size());
        Boolean originalStillPresent = false;
        Boolean resultPersisted = false;
        Boolean linked = false;
        Boolean addressMatches = false;
        for (EmailMessageRelation row : afterRows) {
            if (beforeRows.size() == 1 && row.Id == beforeRows[0].Id) originalStillPresent = true;
            if (row.Id == resultId) resultPersisted = true;
            if (row.RelationId == recipient.Id) {
                linked = true;
                addressMatches = row.RelationAddress == recipient.Email;
            }
        }
        observation.put('originalStillPresent', originalStillPresent);
        observation.put('resultPersisted', resultPersisted);
        observation.put('linked', linked);
        observation.put('addressMatches', addressMatches);
        return observation;
    }
    public static String payload() {
        return JSON.serialize(new Map<String,Object>{'same' => observe(true), 'distinct' => observe(false)});
    }
}
