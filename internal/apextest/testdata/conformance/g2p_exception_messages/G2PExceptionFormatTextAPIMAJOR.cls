@IsTest private class G2PExceptionFormatTextAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned format');
        List<String> values = new List<String>{String.format('value={0}',new List<String>{String.valueOf(e)}),String.format('value={0}',new List<String>{'format control'})};
        System.assert(false, 'G2P|' + JSON.serialize(values));

}
}
