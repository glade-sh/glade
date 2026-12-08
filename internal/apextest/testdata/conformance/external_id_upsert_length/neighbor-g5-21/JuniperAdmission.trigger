trigger JuniperAdmission on JuniperRow__c (before insert, before update) {
    for (JuniperRow__c row : Trigger.new) {
        System.debug('G5=trigger:' + row.Name + ':' + row.Key__c);
        if (row.Name == 'replace') row.Key__c = 'abcdef';
    }
}
