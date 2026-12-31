@IsTest private class ShCaseTest {
    @IsTest static void nothing() { ShKit.grant('Case', 'nothing'); }
    @IsTest static void userRead() { ShKit.grant('Case', 'userRead'); }
    @IsTest static void userEdit() { ShKit.grant('Case', 'userEdit'); }
    @IsTest static void groupRead() { ShKit.grant('Case', 'groupRead'); }
    @IsTest static void roleRead() { ShKit.grant('Case', 'roleRead'); }
    @IsTest static void userBelow() { ShKit.grant('Case', 'userBelow'); }
    @IsTest static void ownerRule() { ShKit.grant('Case', 'ownerRule'); }
    @IsTest static void criteriaRule() { ShKit.grant('Case', 'criteriaRule'); }
    @IsTest static void ownChild() { ShKit.grant('Case', 'ownChild'); }
    @IsTest static void removed() { ShKit.grant('Case', 'removed'); }
    @IsTest static void moved() { ShKit.grant('Case', 'moved'); }
}
