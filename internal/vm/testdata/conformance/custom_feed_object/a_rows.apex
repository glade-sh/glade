Sfb__c r = new Sfb__c(Name = 'p'); insert r;
String o = 'afterInsert=';
for (Sfb__Feed x : [SELECT Id, Type FROM Sfb__Feed WHERE ParentId = :r.Id]) o += x.Type + ',';
r.Name = 'p2'; update r;
o += '|afterRename=' + [SELECT Id FROM Sfb__Feed WHERE ParentId = :r.Id].size();
FeedItem f = new FeedItem(ParentId = r.Id, Body = 'hi'); insert f;
for (Sfb__Feed x : [SELECT Id, Type, Body, Title, ParentId, Parent.Name, CreatedById, CreatedBy.Id, InsertedById, CommentCount, LikeCount, IsDeleted, IsRichText, BestCommentId, RelatedRecordId FROM Sfb__Feed WHERE ParentId = :r.Id AND Id = :f.Id])
  o += '|row type=' + x.Type + ',body=' + x.Body + ',title=' + x.Title + ',parentOk=' + (x.ParentId == r.Id) + ',pname=' + x.Parent.Name + ',by=' + (x.CreatedById == UserInfo.getUserId()) + ',ins=' + (x.InsertedById == UserInfo.getUserId()) + ',cc=' + x.CommentCount + ',lc=' + x.LikeCount + ',del=' + x.IsDeleted + ',rich=' + x.IsRichText + ',cls=' + String.valueOf(x.getSObjectType()) + ',idType=' + String.valueOf(x.Id.getSObjectType());
for (Sfb__c p : [SELECT Id, (SELECT Id, Body FROM Feeds ORDER BY Body NULLS FIRST) FROM Sfb__c WHERE Id = :r.Id]) { o += '|sub=' + p.Feeds.size(); }
o += '|noWhere=' + ([SELECT Id FROM Sfb__Feed LIMIT 5].size() > 0);
delete r;
o += '|afterDelete=' + [SELECT Id FROM Sfb__Feed WHERE ParentId = :r.Id].size() + ',all=' + [SELECT Id FROM Sfb__Feed WHERE ParentId = :r.Id ALL ROWS].size() + ',item=' + [SELECT Id FROM FeedItem WHERE Id = :f.Id].size();
undelete r;
o += '|afterUndelete=' + [SELECT Id FROM Sfb__Feed WHERE ParentId = :r.Id].size();
System.assert(false, 'OUT:' + o);
