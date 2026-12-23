@IsTest public without sharing class MetricRelay {
    public static String forwardInsert() {
        return MetricWriter.observeInsert();
    }
}
