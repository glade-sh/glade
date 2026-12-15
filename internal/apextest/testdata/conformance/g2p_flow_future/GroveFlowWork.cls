public class GroveFlowWorkVERSION {
    public static Boolean rejectCallback = false;
    public class CallbackException extends Exception {}
    @InvocableMethod(label='Submit future work')
    public static void submit() { runLater(rejectCallback); }
    @future public static void runLater(Boolean reject) {
        if (reject) throw new CallbackException('flow callback ran');
        System.debug('GroveFlowSuccessVERSION');
    }
}
