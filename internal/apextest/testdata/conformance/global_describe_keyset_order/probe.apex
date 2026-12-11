Map<String, Schema.SObjectType> holder = Schema.getGlobalDescribe();
Set<String> live = holder.keySet();
for (Integer phase = 0; phase < 3; phase++) {
    if (phase == 1) {
        try { System.debug(LoggingLevel.ERROR, 'KEY_REVIEW|remove|' + live.remove('account') + '|' + holder.containsKey('account')); }
        catch (Exception ex) { System.debug(LoggingLevel.ERROR, 'KEY_REVIEW|remove|' + ex.getTypeName()); }
    }
    Set<String> keys = phase == 2 ? holder.keySet() : live;
    List<String> selected = new List<String>();
    for (String key : keys) {
        if (key == 'zebrareview__c' || key == 'alphareview__c' || key == 'cfg__mdt') selected.add(key);
    }
    System.debug(LoggingLevel.ERROR, 'KEY_REVIEW|keyset_' + phase + '|' + String.join(selected, ','));
}
