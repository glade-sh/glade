@IsTest private class G2PExceptionSetDisplayAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned payload');
        System.assert(false, 'G2P|' + JSON.serialize(new List<String>{String.valueOf(new Set<Exception>{e}),String.valueOf(new Set<String>{'set control'})}));

}
}
