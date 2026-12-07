public class ProbeMembership {
    public static void link(Set<Id> candidates) {
        List<User> eligible = [SELECT Id FROM User WHERE Id IN :candidates AND Profile.Name = 'Standard User'];
        if (eligible.isEmpty()) return;
        Group target = [SELECT Id FROM Group WHERE DeveloperName = 'ProbeTriggered' LIMIT 1];
        List<GroupMember> links = new List<GroupMember>();
        for (User u : eligible) {
            links.add(new GroupMember(GroupId = target.Id, UserOrGroupId = u.Id));
        }
        insert links;
    }
    @future
    public static void linkAfterCommit(Set<Id> candidates) {
        link(candidates);
    }
}
