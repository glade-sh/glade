@IsTest private class G2P582TestV50 {  @IsTest static void probe() { Map<String,String> vals = new Map<String,String>();
for(String ns : new List<String>{null,'QuartzMissing','System','Database','Schema'}) { for(String leaf : new List<String>{'Tile','Shape','Shade','MissingLeaf'}) { Type found=Type.forName(ns,'G2P582TargetV50.'+leaf); vals.put(String.valueOf(ns)+'_'+leaf,found==null?'null':found.getName()); } }
System.assert(false, 'G2P|' + JSON.serialize(vals)); } }
