@IsTest private class ShOpportunityTest {
    @IsTest static void nothing() { ShKit.grant('Opportunity', 'nothing'); }
    @IsTest static void userRead() { ShKit.grant('Opportunity', 'userRead'); }
    @IsTest static void userEdit() { ShKit.grant('Opportunity', 'userEdit'); }
    @IsTest static void groupRead() { ShKit.grant('Opportunity', 'groupRead'); }
    @IsTest static void roleRead() { ShKit.grant('Opportunity', 'roleRead'); }
    @IsTest static void userBelow() { ShKit.grant('Opportunity', 'userBelow'); }
    @IsTest static void ownerRule() { ShKit.grant('Opportunity', 'ownerRule'); }
    @IsTest static void criteriaRule() { ShKit.grant('Opportunity', 'criteriaRule'); }
    @IsTest static void ownChild() { ShKit.grant('Opportunity', 'ownChild'); }
    @IsTest static void removed() { ShKit.grant('Opportunity', 'removed'); }
    @IsTest static void moved() { ShKit.grant('Opportunity', 'moved'); }
    @IsTest static void team() { ShKit.grant('Opportunity', 'team'); }
}
