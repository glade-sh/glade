@IsTest private class OfpTestB {
    @IsTest static void plain_CaseOwner() { OfpKit.root('B', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('B', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('B', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('B', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('B', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('B', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('B', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('B', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('B', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('B', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('B', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('B', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('B', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('B', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('B', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('B', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('B', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('B', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('B', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('B', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('B', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('B', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('B'); }
}
