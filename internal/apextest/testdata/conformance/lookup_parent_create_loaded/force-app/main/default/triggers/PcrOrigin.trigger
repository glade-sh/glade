trigger PcrOrigin on Account (after insert) {
    if (!PcrHelper.armed) return;
    List<String> out = new List<String>();
    for (String t : new List<String>{'Swarm', 'ProductItem', 'DevopsEnvDeployment', 'ContentWorkspacePermission', 'LiveChatTranscript'}) {
        out.add(t + '=' + PcrHelper.go(t, 1, 'statement'));
    }
    PcrHelper.fromTrigger = String.join(out, ' ; ');
}
