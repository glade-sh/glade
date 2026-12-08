@IsTest private class G2PExceptionAssertAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned payload');
        List<String> values = new List<String>();
        try { System.assert(false, e); } catch (System.AssertException caught) { values.add(caught.getMessage()); }
        try { System.assert(false, 'assert control'); } catch (System.AssertException caught) { values.add(caught.getMessage()); }
        System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
