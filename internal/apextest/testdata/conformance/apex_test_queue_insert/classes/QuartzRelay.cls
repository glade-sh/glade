public without sharing class QuartzRelay {
    public static void relay(System.Callable callback) {
        callback.call('enqueue', new Map<String, Object>());
    }
}
