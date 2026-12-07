public class ProfileFilteredUserMigrationFixture {
    public static Account accountWithEligibleOwner() {
        Id currentId = UserInfo.getUserId();
        User runningUser = [SELECT Profile.Name FROM User WHERE Id = :currentId];
        Set<String> eligible = new Set<String>{runningUser.Profile.Name};
        List<User> users = [SELECT Id FROM User WHERE Profile.Name IN :eligible];
        Map<Id, User> ownersById = new Map<Id, User>(users);
        System.assert(ownersById.containsKey(currentId), 'Expected the running user among eligible owners');
        return new Account(OwnerId = ownersById.get(currentId).Id);
    }
}
