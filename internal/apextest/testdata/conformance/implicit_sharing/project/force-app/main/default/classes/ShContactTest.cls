@IsTest private class ShContactTest {
    @IsTest static void nothing() { ShKit.grant('Contact', 'nothing'); }
    @IsTest static void userRead() { ShKit.grant('Contact', 'userRead'); }
    @IsTest static void userEdit() { ShKit.grant('Contact', 'userEdit'); }
    @IsTest static void groupRead() { ShKit.grant('Contact', 'groupRead'); }
    @IsTest static void roleRead() { ShKit.grant('Contact', 'roleRead'); }
    @IsTest static void userBelow() { ShKit.grant('Contact', 'userBelow'); }
    @IsTest static void ownerRule() { ShKit.grant('Contact', 'ownerRule'); }
    @IsTest static void criteriaRule() { ShKit.grant('Contact', 'criteriaRule'); }
    @IsTest static void ownChild() { ShKit.grant('Contact', 'ownChild'); }
    @IsTest static void removed() { ShKit.grant('Contact', 'removed'); }
    @IsTest static void moved() { ShKit.grant('Contact', 'moved'); }
}
