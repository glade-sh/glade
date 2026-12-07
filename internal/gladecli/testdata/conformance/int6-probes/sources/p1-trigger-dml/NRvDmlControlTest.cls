@IsTest private class NRvDmlControlTest {
    @IsTest static void triggerFailureType() {
        try {
            insert new Contact(LastName='P1 trigger control');
            System.assert(false, 'insert succeeded');
        } catch (DmlException e) {
            System.assertEquals('System.DmlException', e.getTypeName());
        }
    }
}
