public class Other {
    public static String observe() {
        Database.SaveResult bare = EventBus.publish(new Evt__e());
        Database.SaveResult qualified = System.EventBus.publish(new Evt__e());
        return 'bareNull=' + (bare == null) + ',qualifiedSuccess=' + qualified.isSuccess();
    }
}
