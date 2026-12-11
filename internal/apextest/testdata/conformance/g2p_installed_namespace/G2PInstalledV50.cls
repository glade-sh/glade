@IsTest
private class G2PInstalledV50 {
    @IsTest static void probe() {
        Map<String, String> observed = new Map<String, String>();
        for (String ns : new List<String>{'gladens001', null, 'QuartzMissing'}) {
            for (String leaf : new List<String>{'Tile', 'Shape', 'Shade', 'MissingLeaf'}) {
                Type found = Type.forName(ns, 'G2P582TargetV50.' + leaf);
                observed.put(String.valueOf(ns) + '_' + leaf, found == null ? 'null' : found.getName());
            }
        }
        System.assert(false, 'G2P|' + JSON.serialize(observed));
    }
}
