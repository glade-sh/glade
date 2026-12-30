@IsTest private class OfpTestF {
    @IsTest static void plain_CaseOwner() { OfpKit.root('F', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('F', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('F', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('F', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('F', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('F', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('F', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('F', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('F', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('F', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('F', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('F', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('F', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('F', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('F', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('F', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('F', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('F', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('F', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('F', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('F', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('F', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('F'); }
}
