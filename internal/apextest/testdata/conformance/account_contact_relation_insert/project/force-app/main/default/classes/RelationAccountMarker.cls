public class RelationAccountMarker {
    public static void mark(List<AccountContactRelation> inserted) {
        Map<Id, Account> changes = new Map<Id, Account>();
        for (AccountContactRelation relation : inserted) {
            changes.put(relation.AccountId, new Account(
                Id = relation.AccountId,
                Description = relation.IsDirect ? 'direct' : 'indirect'
            ));
        }
        update changes.values();
    }
}
