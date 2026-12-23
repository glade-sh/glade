@IsTest private class NpOmitTest {
    @IsTest static void entryMap() {
        System.assertEquals(true, Schema.getGlobalDescribe().get('threatdetectionfeedback').getDescribe().fields.getMap().get('userid').getDescribe().isNamePointing());
    }
    @IsTest static void typedToken() {
        System.assertEquals(true, Schema.ThreatDetectionFeedback.UserId.getDescribe().isNamePointing());
    }
    @IsTest static void helper() {
        System.assertEquals(true, NpOmitReader.read());
    }
}
