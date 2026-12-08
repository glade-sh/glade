public without sharing class ProbeGroupSystem {
    public static Database.SaveResult addMember(Id target, Id member) {
        return Database.insert(new GroupMember(GroupId = target, UserOrGroupId = member), false);
    }
    public static Database.SaveResult explicitMode(Id target, Id member, AccessLevel mode) {
        return Database.insert(new GroupMember(GroupId = target, UserOrGroupId = member), false, mode);
    }
}
