public class Fold9LocaleFinalizer implements Finalizer {
    public void execute(FinalizerContext context) {
        Integer size = User.LocaleSidKey.getDescribe().getPicklistValues().size();
        insert new Account(Name='fold9-locale-finalizer-' + size);
    }
}
