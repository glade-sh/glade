@IsTest
private class FlsSavedProbeTest {
    @IsTest
    static void savedRead() {
        Contact person = new Contact(LastName = 'Probe');
        Boolean optOut = person.HasOptedOutOfEmail;
        Boolean doNotCall = person.DoNotCall;
        Map<String, Schema.SObjectField> fields = Schema.SObjectType.Contact.fields.getMap();
        System.assert(false, 'P|fls|saved|optout=' + optOut + '|donotcall=' + doNotCall
            + '|map_optout=' + fields.containsKey('hasoptedoutofemail') + '|map_donotcall=' + fields.containsKey('donotcall')
            + '|accessible_optout=' + Schema.SObjectType.Contact.fields.HasOptedOutOfEmail.isAccessible()
            + '|accessible_donotcall=' + Schema.SObjectType.Contact.fields.DoNotCall.isAccessible());
    }
}
