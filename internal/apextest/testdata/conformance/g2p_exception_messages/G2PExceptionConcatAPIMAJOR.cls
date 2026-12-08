@IsTest private class G2PExceptionConcatAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned payload');
        System.assert(false, 'G2P|' + JSON.serialize(new List<String>{'' + e, 'concat' + ' control'}));

}
}
