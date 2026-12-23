trigger WispAccountPut on Account (before insert) {
    SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
    try {
        entry.put('Status', 'Completed');
        WispState.obs = 'PUT=' + String.valueOf(entry.get('Status'));
    } catch (SObjectException error) {
        WispState.obs = 'EXC ' + error.getMessage();
    }
}
