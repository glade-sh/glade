public class JobTyped implements Database.Batchable<SObject> {
    public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>{new Account(Name='one'), new Contact(LastName='two')}; }
    public void execute(Database.BatchableContext c, List<Contact> scope) {
        Object actual = scope;
        List<SObject> rows = scope;
        String shape = actual instanceof List<Contact> ? 'contact' : actual instanceof List<SObject> ? 'sobject' : 'other';
        insert new Account(Name = shape + ' ' + rows.size() + ' ' + rows[0].getSObjectType() + ' ' + rows[1].getSObjectType());
    }
    public void finish(Database.BatchableContext c) {}
}
