@IsTest private class LookupConstructorInputs {
    static void emit(String channel, Object observation) {
        System.debug(LoggingLevel.ERROR, channel + '|' + JSON.serialize(observation));
    }
    @IsTest static void constructorDefaults() {
        for (String spec : new List<String>{'OperatingHours.TimeZone','ReturnOrderLineItem.QuantityReturned'}) {
            List<String> parts = spec.split('\\.');
            Schema.SObjectType objectType = Schema.getGlobalDescribe().get(parts[0]);
            Object blank = objectType.newSObject(null, false).get(parts[1]);
            Object loaded = objectType.newSObject(null, true).get(parts[1]);
            emit('CONSTRUCTOR', new List<Object>{spec, blank, String.valueOf(loaded)});
        }
    }
}
