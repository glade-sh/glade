@IsTest
private class ApprovalPreflightProbeTest {
    @IsTest static void capture() {
        List<String> observations = new List<String>();
        for (String mode : new List<String>{'Owner', 'Unsupported'}) {
            for (String processName : new List<String>{'Owned_Active', 'Probe_Missing_Process', 'Owned_Inactive'}) {
                Account target = new Account(Name='Approval preflight probe');
                insert target;
                ApprovalPreflightProbe.Check check = ApprovalPreflightProbe.preflight(mode);
                observations.add('PROBE|' + mode + '|' + processName + '|preflight|' + check.valid + '|' + check.directive + '|END');
                Approval.ProcessSubmitRequest req = new Approval.ProcessSubmitRequest();
                req.setObjectId(target.Id);
                req.setProcessDefinitionNameOrId(processName);
                try {
                    Approval.ProcessResult result = Approval.process(req);
                    observations.add('PROBE|' + mode + '|' + processName + '|result|' + result.isSuccess() + '|' + result.getInstanceStatus() + '|errorsNull=' + (result.getErrors() == null) + '|END');
                    if (result.getErrors() != null) for (Database.Error problem : result.getErrors()) {
                        observations.add('PROBE|' + mode + '|' + processName + '|error|' + problem.getStatusCode() + '|END');
                    }
                } catch (DmlException problem) {
                    observations.add('PROBE|' + mode + '|' + processName + '|exception|' + problem.getTypeName() + '|' + problem.getDmlStatusCode(0) + '|' + problem.getDmlMessage(0) + '|END');
                }
            }
        }
        System.assert(false, 'CAPTURE_BEGIN' + JSON.serialize(observations) + 'CAPTURE_END');
    }
}
