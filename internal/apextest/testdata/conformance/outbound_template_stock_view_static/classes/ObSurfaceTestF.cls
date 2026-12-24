@IsTest(SeeAllData=false) private class ObSurfaceTestF {
    @IsTest static void probe() {
        ObSurface x = new ObSurface(); x.many = ObSurface.all(); x.one = new OutboundEngagementTmplView();
        ObSurface.Box b = new ObSurface.Box(); b.rows.putAll(x.many);
        System.assert(false, 'OB|' + ObSurface.total(x.many) + ObSurface.kind(x.one) + b.rows.size());
    }
    @IsTest static void asUser() {
        Integer n; System.runAs(new User(Id = UserInfo.getUserId())) { n = [SELECT Id FROM OutboundEngagementTmplView].size(); }
        System.assert(false, 'OB|' + n);
    }
    @IsTest static void trig() {
        insert new Account(Name = 'Ob'); System.assert(false, 'OB|' + ObState.out);
    }
}
