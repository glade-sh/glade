public class CaseAssignmentProbe {
    public static String observe(Boolean useHeader, String newSubject) {
        Id queueId = [SELECT Id FROM Group
                      WHERE Type = 'Queue' AND DeveloperName = 'AssignmentProbeQueue'].Id;
        Id userId = UserInfo.getUserId();
        Case c = new Case(Subject = 'Assignment probe', Origin = 'Web', Status = 'New');
        insert c;
        Id startingOwner = [SELECT OwnerId FROM Case WHERE Id = :c.Id].OwnerId;
        if (useHeader) {
            Database.DMLOptions opt = new Database.DMLOptions();
            opt.assignmentRuleHeader.useDefaultRule = true;
            c.setOptions(opt);
        }
        c.Subject = newSubject;
        update c;
        Case saved = [SELECT OwnerId, Subject FROM Case WHERE Id = :c.Id];
        return String.valueOf(startingOwner == userId) + '|' +
               String.valueOf(saved.Subject == newSubject) + '|' +
               String.valueOf(saved.OwnerId == queueId) + '|' +
               String.valueOf(saved.OwnerId == userId);
    }
}
