public class AddressDescribe67 {
    public static void run() {
        Map<String, Schema.SObjectField> fields = Contact.SObjectType.getDescribe().fields.getMap();
        Schema.SObjectField code = fields.get('MailingCountryCode');
        System.debug(code == null ? 'missing' : String.valueOf(code.getDescribe().getPicklistValues().size()));
        List<String> codes = new List<String>();
        if (code != null) {
            for (Schema.PicklistEntry entry : code.getDescribe().getPicklistValues()) {
                codes.add(entry.getValue());
            }
        }
        System.debug('CODES=' + JSON.serialize(codes));
        System.debug('CONTROLS=' + (fields.get('LastName') != null) + ',' + (fields.get('MailingCountry') != null) + ',' + (fields.get('MailingStateCode') != null) + ',' + (fields.get('NoSuchAddressField__c') != null));
    }
}
