@IsTest private class G2PExceptionEmptyAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('');
        List<String> values = new List<String>{e.getMessage()};
        e.setMessage('empty control');
        values.add(e.getMessage());
        System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
