@IsTest private class OfpTestD {
    @IsTest static void plain_CaseOwner() { OfpKit.root('D', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('D', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('D', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('D', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('D', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('D', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('D', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('D', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('D', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('D', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('D', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('D', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('D', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('D', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('D', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('D', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('D', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('D', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('D', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('D', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('D', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('D', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('D'); }
}
