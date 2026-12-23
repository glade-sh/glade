@IsTest
private without sharing class request_put_previous {
    @IsTest
    static void probe() {
        String outcome;
        try {
            SObject child = new DevopsRequestInfo(ParentRequestInfoId = UserInfo.getUserId());
            Object prior = child.put('ParentRequestInfoId', null);
            outcome = prior == UserInfo.getUserId() ? 'prior' : 'other';
        } catch (Exception ex) {
            outcome = ex.getTypeName();
        }
        System.assertEquals('prior', outcome);
    }
}
