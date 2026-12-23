trigger ZqAcctRoleTrigger on Account (before insert) {
    List<UserRole> r = [SELECT Id, PortalRole FROM UserRole LIMIT 1];
}
