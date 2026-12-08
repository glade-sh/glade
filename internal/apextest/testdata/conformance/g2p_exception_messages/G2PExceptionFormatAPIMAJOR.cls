@IsTest private class G2PExceptionFormatAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned format');
        List<String> values = new List<String>{String.format('value={0}',new List<Object>{e}),String.format('value={0}',new List<Object>{'format control'})};
        System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
