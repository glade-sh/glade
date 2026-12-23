@IsTest private class PcrLoadedTest {
    static String observe(String type) {
        if (PcrHelper.token(type) == null) return type + '|ABSENT';
        return type + '|L:' + PcrHelper.loadedMap(type)
            + '|s1:' + PcrHelper.go(type, 1, 'statement')
            + '|s2:' + PcrHelper.go(type, 2, 'statement')
            + '|p2:' + PcrHelper.go(type, 2, 'partial')
            + '|a1:' + PcrHelper.go(type, 1, 'dbAll')
            + '|u1:' + PcrHelper.go(type, 1, 'user')
            + '|y1:' + PcrHelper.go(type, 1, 'system')
            + '|plain:' + PcrHelper.run(PcrHelper.rows(type, 1, false), 'statement')
            + '|m:' + PcrHelper.go(type, 1, 'msg');
    }
    @IsTest static void swarm() { System.assert(false, observe('Swarm')); }
    @IsTest static void productItem() { System.assert(false, observe('ProductItem')); }
    @IsTest static void devopsEnvDeployment() { System.assert(false, observe('DevopsEnvDeployment')); }
    @IsTest static void contentWorkspacePermission() { System.assert(false, observe('ContentWorkspacePermission')); }
    @IsTest static void liveChatTranscript() { System.assert(false, observe('LiveChatTranscript')); }
    @IsTest static void contentWorkspace() { System.assert(false, observe('ContentWorkspace')); }
    @IsTest static void contentWorkspaceMember() { System.assert(false, observe('ContentWorkspaceMember')); }
    @IsTest static void product2() { System.assert(false, observe('Product2')); }
}
