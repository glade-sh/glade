@IsTest private class OfpTestG {
    @IsTest static void plain_CaseOwner() { OfpKit.root('G', '', 'Case', 'Owner'); }
    @IsTest static void plain_LeadOwner() { OfpKit.root('G', '', 'Lead', 'Owner'); }
    @IsTest static void plain_TaskOwner() { OfpKit.root('G', '', 'Task', 'Owner'); }
    @IsTest static void plain_EventOwner() { OfpKit.root('G', '', 'Event', 'Owner'); }
    @IsTest static void plain_OfpOwner() { OfpKit.root('G', '', 'Ofp__c', 'Owner'); }
    @IsTest static void plain_TaskWho() { OfpKit.root('G', '', 'Task', 'Who'); }
    @IsTest static void plain_TaskWhat() { OfpKit.root('G', '', 'Task', 'What'); }
    @IsTest static void plain_EventWho() { OfpKit.root('G', '', 'Event', 'Who'); }
    @IsTest static void plain_EventWhat() { OfpKit.root('G', '', 'Event', 'What'); }
    @IsTest static void plain_clauses() { OfpKit.clauses('G', ''); }
    @IsTest static void plain_controls() { OfpKit.controls('G', ''); }
    @IsTest static void user_CaseOwner() { OfpKit.root('G', ' WITH USER_MODE', 'Case', 'Owner'); }
    @IsTest static void user_LeadOwner() { OfpKit.root('G', ' WITH USER_MODE', 'Lead', 'Owner'); }
    @IsTest static void user_TaskOwner() { OfpKit.root('G', ' WITH USER_MODE', 'Task', 'Owner'); }
    @IsTest static void user_EventOwner() { OfpKit.root('G', ' WITH USER_MODE', 'Event', 'Owner'); }
    @IsTest static void user_OfpOwner() { OfpKit.root('G', ' WITH USER_MODE', 'Ofp__c', 'Owner'); }
    @IsTest static void user_TaskWho() { OfpKit.root('G', ' WITH USER_MODE', 'Task', 'Who'); }
    @IsTest static void user_TaskWhat() { OfpKit.root('G', ' WITH USER_MODE', 'Task', 'What'); }
    @IsTest static void user_EventWho() { OfpKit.root('G', ' WITH USER_MODE', 'Event', 'Who'); }
    @IsTest static void user_EventWhat() { OfpKit.root('G', ' WITH USER_MODE', 'Event', 'What'); }
    @IsTest static void user_clauses() { OfpKit.clauses('G', ' WITH USER_MODE'); }
    @IsTest static void user_controls() { OfpKit.controls('G', ' WITH USER_MODE'); }
    @IsTest static void inline1() { OfpKit.inline1('G'); }
}
