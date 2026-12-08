Savepoint undo = Database.setSavepoint();
Group g = new Group(Name = 'Probe group', Type = 'Regular');
insert g;
insert new GroupMember(GroupId = g.Id, UserOrGroupId = UserInfo.getUserId());
System.assertEquals(1, [SELECT COUNT() FROM GroupMember WHERE GroupId = :g.Id]);
System.assertEquals(1, [SELECT COUNT() FROM GroupMember WHERE GroupId = :g.Id AND UserOrGroupId = :UserInfo.getUserId()]);
Database.rollback(undo);
