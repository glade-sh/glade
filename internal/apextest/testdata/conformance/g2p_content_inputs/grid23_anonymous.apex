Account account = new Account(Name='Gale Finch Feed');
insert account;
FeedItem post = new FeedItem(ParentId=account.Id,Body='Invented Finch Post');
Database.SaveResult feedSetup = Database.insert(post,false);
Map<String,Map<String,Object>> inputs = new Map<String,Map<String,Object>>{
    'FeedAttachment'=>new Map<String,Object>{'Type'=>'Content','FeedEntityId'=>post.Id,'RecordId'=>null},
    'ContentDistribution'=>new Map<String,Object>{'Name'=>'Gale Finch Distribution'},
    'Image'=>new Map<String,Object>{'Name'=>'','Title'=>'','ContentDocumentId'=>'069000000000001'}
};
Map<String,Object> seen = new Map<String,Object>();
if (!feedSetup.isSuccess()) seen.put('feedSetup', R5G1Support.errors(feedSetup.getErrors()));
for (String kind : inputs.keySet()) {
    try { seen.put(kind,R5G1Support.errors(Database.insert(R5G1Support.row(kind,inputs.get(kind)),false).getErrors())); }
    catch (Exception issue) { seen.put(kind,new List<Object>{'setup',issue.getMessage()}); }
}
R5G1Support.observe(seen);
