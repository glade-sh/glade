@IsTest private class OfpTestE {
    @IsTest static void plain_CaseOwner() { OfpKit.root('E', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('E', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('E', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('E', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('E', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('E', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('E', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('E', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('E', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('E', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('E', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('E', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('E', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('E', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('E', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('E', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('E', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('E', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('E', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('E', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('E', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('E', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('E'); }
}
