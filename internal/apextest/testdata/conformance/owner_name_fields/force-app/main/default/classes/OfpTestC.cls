@IsTest private class OfpTestC {
    @IsTest static void plain_CaseOwner() { OfpKit.root('C', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('C', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('C', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('C', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('C', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('C', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('C', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('C', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('C', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('C', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('C', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('C', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('C', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('C', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('C', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('C', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('C', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('C', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('C', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('C', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('C', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('C', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('C'); }
}
