public inherited sharing class NpInheritedReader {
    public static Boolean read() {
        return Schema.getGlobalDescribe().get('threatdetectionfeedback').getDescribe().fields.getMap().get('userid').getDescribe().isNamePointing();
    }
}
