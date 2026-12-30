@IsTest private class ShOwnerTest {
    @IsTest static void noRoleInserted() { ShKit.owner('noRole', 'inserted'); }
    @IsTest static void noRoleTransferred() { ShKit.owner('noRole', 'transferred'); }
    @IsTest static void noneInserted() { ShKit.owner('none', 'inserted'); }
    @IsTest static void noneTransferred() { ShKit.owner('none', 'transferred'); }
    @IsTest static void readInserted() { ShKit.owner('read', 'inserted'); }
    @IsTest static void readTransferred() { ShKit.owner('read', 'transferred'); }
    @IsTest static void editInserted() { ShKit.owner('edit', 'inserted'); }
    @IsTest static void editTransferred() { ShKit.owner('edit', 'transferred'); }
}
