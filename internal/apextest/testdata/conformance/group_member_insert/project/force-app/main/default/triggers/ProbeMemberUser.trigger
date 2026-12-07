trigger ProbeMemberUser on User (after insert) {
    Set<Id> candidates = new Set<Id>();
    for (User u : Trigger.new) {
        if (u.LastName == 'ProbeAtInsert') candidates.add(u.Id);
    }
    if (!candidates.isEmpty()) ProbeMembership.link(candidates);
}
