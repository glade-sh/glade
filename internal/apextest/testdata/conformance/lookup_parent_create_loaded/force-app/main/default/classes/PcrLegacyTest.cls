@IsTest private class PcrLegacyTest {
    static final List<String> TYPES = new List<String>{'Swarm', 'ProductItem', 'DevopsEnvDeployment', 'ContentWorkspacePermission', 'LiveChatTranscript'};
    @IsTest static void relayTo68() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrRelay68.go(t, 1, 'statement'));
        System.assert(false, 'legacyRelayTo68 ' + String.join(out, ' ; '));
    }
    @IsTest static void direct() {
        List<String> out = new List<String>();
        for (String t : TYPES) out.add(t + '=' + PcrHelper.go(t, 1, 'statement'));
        System.assert(false, 'legacyDirect ' + String.join(out, ' ; '));
    }
}
