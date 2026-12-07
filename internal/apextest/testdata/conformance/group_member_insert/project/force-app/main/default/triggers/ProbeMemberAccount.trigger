trigger ProbeMemberAccount on Account (after update) {
    Set<Id> candidates = new Set<Id>();
    for (Account a : Trigger.new) {
        if (a.Name == 'ProbeUpdated' && Trigger.oldMap.get(a.Id).Name != a.Name) {
            candidates.add(a.OwnerId);
        }
    }
    if (!candidates.isEmpty()) ProbeMembership.linkAfterCommit(candidates);
}
