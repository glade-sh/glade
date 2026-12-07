@IsTest
private class ApprovalWithoutProcess {
    @IsTest static void submit() {
        Account record = new Account(Name = 'Needs Approval');
        insert record;
        Approval.ProcessSubmitRequest request = new Approval.ProcessSubmitRequest();
        request.setObjectId(record.Id);
        Approval.process(request, true);
    }
}
