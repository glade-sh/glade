public class Fold9LocaleQueue implements Queueable {
    public void execute(QueueableContext context) {
        Integer size = User.LocaleSidKey.getDescribe().getPicklistValues().size();
        insert new Account(Name='fold9-locale-parent-' + size);
        System.attachFinalizer(new Fold9LocaleFinalizer());
    }
}
