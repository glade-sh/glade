public without sharing class NpState {
    public static Boolean last;
    public static Boolean read() {
        return Schema.getGlobalDescribe().get('threatdetectionfeedback').getDescribe().fields.getMap().get('userid').getDescribe().isNamePointing();
    }
    @future public static void later() {
        insert new Account(Name = 'NpFuture ' + read());
    }
}
