trigger G2pTextTrigger on Account (before insert, before update) {
    for (Account row : Trigger.new) {
        if (row.Name == 'G2pTextFlow') {
            G2pTextProbe.beforeImage = new List<String>{row.G2pTextFlowSaw__c, row.Site, row.G2pTextAssigned__c};
        } else if (row.Name == 'G2pTextArea') {
            G2pTextProbe.beforeImage = new List<String>{row.Description, row.G2pTextLong__c};
        }
    }
}
