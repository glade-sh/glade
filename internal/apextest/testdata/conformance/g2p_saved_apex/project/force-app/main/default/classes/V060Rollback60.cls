public class V060Rollback60 {
    public static void perform() {
        Savepoint prior = Database.setSavepoint();
        insert new Account(Name='V060-rollback');
        Database.rollback(prior);
    }
}
