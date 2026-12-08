String variant = 'VARIANT';
Schema.SObjectType channelType = Schema.getGlobalDescribe().get('MessagingChannel');
if (channelType == null) {
    System.debug('R4G2|PROBENUM|MessagingChannel unavailable');
} else {
    String name = 'BirchChannel' + String.valueOf(Crypto.getRandomInteger()).replace('-','');
    SObject channel = channelType.newSObject();
    channel.put('DeveloperName',name);
    channel.put('MasterLabel',name);
    channel.put('MessagingPlatformKey',name);
    if (variant != 'omitted') {
        channel.put('MessageType',variant == 'null' ? null : (variant.startsWith('invalid') ? 'UnknownKind' : 'Text'));
    }
    if (variant == 'missingQueue') {
        channel.put('TargetQueueId',(Id)(Group.SObjectType.getDescribe().getKeyPrefix() + '000000000001'));
    } else if (variant.endsWith('Queue')) {
        channel.put('TargetQueueId',UserInfo.getUserId());
    }
    Database.SaveResult result = Database.insert(channel,false);
    if (result.isSuccess()) {
        System.debug('R4G2|PROBENUM|OK');
    } else {
        Database.Error error = result.getErrors()[0];
        System.debug('R4G2|PROBENUM|' + error.getStatusCode() + '[' +
            String.join(error.getFields(),',') + ']:' + error.getMessage());
    }
}
