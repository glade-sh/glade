public class ProfileFilteredUserProbe {
    private static List<User> eligibleUsers(Set<String> eligible) {
        return [SELECT Id FROM User WHERE Profile.Name IN :eligible];
    }

    public static Map<String, Object> observe() {
        List<User> absent = eligibleUsers(new Set<String>{'SampleAbsentProfile'});
        Map<String, Object> result = new Map<String, Object>{'absentCount' => absent.size()};
        try {
            Id ownerId = absent[0].Id;
        } catch (ListException e) {
            result.put('absentIndexError', e.getTypeName() + ': ' + e.getMessage());
        }

        Id currentId = UserInfo.getUserId();
        User runningUser = [SELECT Profile.Name FROM User WHERE Id = :currentId];
        List<User> matching = eligibleUsers(new Set<String>{runningUser.Profile.Name});
        Map<Id, User> byId = new Map<Id, User>(matching);
        result.put('profileNamePresent', runningUser.Profile.Name != null);
        result.put('runningUserEligible', byId.containsKey(currentId));
        Account account = ProfileFilteredUserMigrationFixture.accountWithEligibleOwner();
        result.put('ownerMatches', account.OwnerId == currentId);
        return result;
    }
}
