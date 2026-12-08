@isTest static void runIdentity() {
    ProbeList__c present = new ProbeList__c(Name='Gate058', Text__c='present');
    insert present;
    ProbeList__c loaded = ProbeList__c.getValues('Gate058');
    ProbeList__c absent = ProbeList__c.getValues('missing058');
    System.debug('G3_058_CONTROL=' + loaded.Text__c + '|' + (absent == null));
    try {
        String text = absent.Text__c;
        System.debug('CS_LIST_VALUE=' + text);
    } catch (Exception e) {
        System.debug('CS_LIST_EXCEPTION=' + e.getTypeName() + '|' + e.getMessage() + '|' + e.getLineNumber());
    }
    Map<String,String> targets = new Map<String,String>();
    Set<String> names = new Set<String>{'RoadLwc','RoadLwcAgain','RoadLwcTwo','RoadAura','RoadAuraTwo','G3AbsentControl'};
    for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
        for (Schema.DescribeTabResult tab : app.getTabs()) {
            if (names.contains(tab.getName())) targets.put(tab.getName(), tab.getSObjectName());
        }
    }
    System.debug('G3_058_ABSENT=' + targets.containsKey('G3AbsentControl'));
    System.debug('OBSERVED|observe|' + JSON.serialize(new Map<String,Object>{
        'count' => targets.size(),
        'sameTarget' => targets.get('RoadLwc') == targets.get('RoadLwcAgain'),
        'distinctLwc' => targets.get('RoadLwc') != targets.get('RoadLwcTwo'),
        'distinctAura' => targets.get('RoadAura') != targets.get('RoadAuraTwo')
    }));
}
