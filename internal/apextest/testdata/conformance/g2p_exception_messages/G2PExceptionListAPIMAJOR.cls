@IsTest private class G2PExceptionListAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned payload');
        System.assert(false, 'G2P|' + JSON.serialize(new List<String>{String.valueOf(new List<Exception>{e}),String.valueOf(new List<String>{'list control'})}));

}
}
