@IsTest private class G2P583TestV50 {  @IsTest static void probe() { Map<String,String> vals = new Map<String,String>();
vals.put('h59LocalTile',G2P583Helper59V50.resolve(null,'G2P582TargetV50.Tile'));
vals.put('h59MissingTile',G2P583Helper59V50.resolve('QuartzMissing','G2P582TargetV50.Tile'));
vals.put('h59LocalMissingLeaf',G2P583Helper59V50.resolve(null,'G2P582TargetV50.MissingLeaf'));
vals.put('h59MissingMissingLeaf',G2P583Helper59V50.resolve('QuartzMissing','G2P582TargetV50.MissingLeaf'));
vals.put('h60LocalTile',G2P583Helper60V50.resolve(null,'G2P582TargetV50.Tile'));
vals.put('h60MissingTile',G2P583Helper60V50.resolve('QuartzMissing','G2P582TargetV50.Tile'));
vals.put('h60LocalMissingLeaf',G2P583Helper60V50.resolve(null,'G2P582TargetV50.MissingLeaf'));
vals.put('h60MissingMissingLeaf',G2P583Helper60V50.resolve('QuartzMissing','G2P582TargetV50.MissingLeaf'));
System.assert(false, 'G2P|' + JSON.serialize(vals)); } }
