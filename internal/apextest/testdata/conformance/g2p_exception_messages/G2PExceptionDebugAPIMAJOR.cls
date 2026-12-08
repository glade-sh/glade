@IsTest private class G2PExceptionDebugAPIMAJOR {
@IsTest static void observe() {

        System.AuraHandledException e = new System.AuraHandledException('owned payload');
        System.debug(LoggingLevel.ERROR, 'G2PDebugAPIMAJOR');
        System.debug(LoggingLevel.ERROR, e);
        System.debug(LoggingLevel.ERROR, 'G2PDoneAPIMAJOR');
        System.assert(false, 'G2P|' + JSON.serialize(new List<String>{'debug control'}));

}
}
