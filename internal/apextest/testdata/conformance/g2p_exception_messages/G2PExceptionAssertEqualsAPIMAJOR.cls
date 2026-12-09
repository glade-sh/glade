@IsTest private class G2PExceptionAssertEqualsAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned payload');
        List<String> values = new List<String>();
        try { System.assertEquals(null, e); } catch (System.AssertException caught) { values.add(caught.getMessage()); }
        System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
