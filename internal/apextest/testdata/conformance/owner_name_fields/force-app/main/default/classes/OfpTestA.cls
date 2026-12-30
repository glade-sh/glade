@IsTest private class OfpTestA {
    @IsTest static void plain_CaseOwner() { OfpKit.root('A', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('A', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('A', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('A', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('A', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('A', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('A', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('A', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('A', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('A', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('A', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('A', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('A', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('A', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('A', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('A', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('A', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('A', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('A', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('A', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('A', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('A', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('A'); }
}
