@IsTest private class PcrTypedTest {
    @IsTest static void typed() {
        List<String> out = new List<String>();
        out.add('Swarm=' + PcrHelper.run(new List<Swarm>{(Swarm) Swarm.SObjectType.newSObject(null, true)}, 'statement'));
        out.add('ProductItem=' + PcrHelper.run(new List<ProductItem>{(ProductItem) ProductItem.SObjectType.newSObject(null, true)}, 'statement'));
        out.add('ContentWorkspacePermission=' + PcrHelper.run(new List<ContentWorkspacePermission>{(ContentWorkspacePermission) ContentWorkspacePermission.SObjectType.newSObject(null, true)}, 'statement'));
        out.add('LiveChatTranscript=' + PcrHelper.run(new List<LiveChatTranscript>{(LiveChatTranscript) LiveChatTranscript.SObjectType.newSObject(null, true)}, 'statement'));
        out.add('newSwarm=' + PcrHelper.run(new List<Swarm>{new Swarm()}, 'statement'));
        out.add('newProductItem=' + PcrHelper.run(new List<ProductItem>{new ProductItem()}, 'statement'));
        out.add('newContentWorkspacePermission=' + PcrHelper.run(new List<ContentWorkspacePermission>{new ContentWorkspacePermission()}, 'statement'));
        System.assert(false, 'typed ' + String.join(out, ' ; '));
    }
}
