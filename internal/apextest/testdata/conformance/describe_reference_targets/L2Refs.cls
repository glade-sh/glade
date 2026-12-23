@IsTest private class L2Refs {
 static void shard(Integer k) {
  Map<String,Schema.SObjectType> g=Schema.getGlobalDescribe(); List<String> names=new List<String>(g.keySet()); names.sort(); List<String> out=new List<String>(); Integer polys=0; Integer i=k; Set<String> missing=new Set<String>();
  for(;i<names.size();i+=8){ if(Limits.getCpuTime()>8500) break;
   for(Schema.SObjectField f:g.get(names[i]).getDescribe().fields.getMap().values()){ Schema.DescribeFieldResult d=f.getDescribe(); List<Schema.SObjectType> r=d.getReferenceTo(); if(r.isEmpty()) continue; polys++;
    for(Schema.SObjectType t:r) if(!g.containsKey(String.valueOf(t).toLowerCase())) out.add(names[i]+'.'+d.getName()+'>'+t); } }
  System.assert(false,'REFS|shard'+k+' objects='+names.size()+' stopped='+(i<names.size()?names[i]:'no')+' refs='+polys+' missing='+String.join(out,','));
 }
 @IsTest static void k0() { shard(0); }
 @IsTest static void k1() { shard(1); }
 @IsTest static void k2() { shard(2); }
 @IsTest static void k3() { shard(3); }
 @IsTest static void k4() { shard(4); }
 @IsTest static void k5() { shard(5); }
 @IsTest static void k6() { shard(6); }
 @IsTest static void k7() { shard(7); }
 @IsTest static void feedLists() { List<String> o=new List<String>(); for(String p:new List<String>{'FeedComment.FeedItemId','FeedItem.ParentId','FeedComment.RelatedRecordId','FeedAttachment.FeedEntityId','FeedLike.FeedItemId','OutgoingEmail.RelatedToId','OutgoingEmailRelation.RelationId'}) { List<String> x=p.split('\\.'); Schema.SObjectType t=Schema.getGlobalDescribe().get(x[0].toLowerCase()); if(t==null){o.add(p+' absent');continue;} Schema.SObjectField f=t.getDescribe().fields.getMap().get(x[1]); if(f==null){o.add(p+' nofield');continue;} List<String> n=new List<String>(); for(Schema.SObjectType r:f.getDescribe().getReferenceTo()) n.add(String.valueOf(r)); o.add(p+' '+n.size()+' '+String.join(n,',')); } System.assert(false,'LISTS|'+String.join(o,'\n')); }
}
