@IsTest private class G2PExceptionSetAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned constructor');
        List<String> values = new List<String>{e.getMessage()};
        e.setMessage('owned replacement');
        values.add(e.getMessage());
        values.add(e.toString());
        values.add(String.valueOf(e));
        try { throw e; } catch (Exception caught) {
            values.add(caught.getMessage());
            values.add(caught.toString());
            values.add(String.valueOf(caught));
        }
        System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
