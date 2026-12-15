@IsTest private class SeededLeadCount {
    @IsTest static void run() {
        User u = PclMsgSupport.community();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert as system new Lead(Company='Fixture', LastName='Row');
        }
        String m;
        System.runAs(u) { m = LeadCountQuery.q(); }
        System.assert(false, 'admin=' + LeadCountQuery.q() + ' community=' + m);
    }
}
