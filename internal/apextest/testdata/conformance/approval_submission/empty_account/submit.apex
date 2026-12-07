Integer defs = [SELECT COUNT() FROM ProcessDefinition WHERE TableEnumOrId='Account'];
String foreignId;
if (lookup == 'foreign_id') {
    ProcessDefinition foreignDefinition = [SELECT Id FROM ProcessDefinition WHERE DeveloperName='Owned_Active' AND TableEnumOrId='Account' LIMIT 1];
    foreignId = String.valueOf(foreignDefinition.Id).substring(0,15);
}
List<String> observed = new List<String>();
for (String mode : new List<String>{'single_default','single_true','single_false','list_default','list_true','list_false'}) {
    SObject p;
    if (lookup == 'foreign_name' || lookup == 'foreign_id') {
        p = new Contact(LastName='Approval probe');
    } else {
        p = new Account(Name='Approval probe');
    }
    insert p;
    Approval.ProcessSubmitRequest req = new Approval.ProcessSubmitRequest();
    req.setObjectId(p.Id);
    if (lookup == 'unknown') req.setProcessDefinitionNameOrId('No_Such_Process');
    if (lookup == 'foreign_name') req.setProcessDefinitionNameOrId('Owned_Active');
    if (lookup == 'foreign_id') req.setProcessDefinitionNameOrId(foreignId);
    List<Approval.ProcessRequest> requests = new List<Approval.ProcessRequest>{req};
    String kind;
    String code = '';
    try {
        Approval.ProcessResult result;
        if (mode == 'single_default') result = Approval.process(req);
        if (mode == 'single_true') result = Approval.process(req,true);
        if (mode == 'single_false') result = Approval.process(req,false);
        if (mode == 'list_default') result = Approval.process(requests)[0];
        if (mode == 'list_true') result = Approval.process(requests,true)[0];
        if (mode == 'list_false') result = Approval.process(requests,false)[0];
        kind = 'result_' + String.valueOf(result.isSuccess());
        if (result.getErrors() != null) for (Database.Error problem : result.getErrors()) code += String.valueOf(problem.getStatusCode());
    } catch (DmlException problem) {
        kind = 'DmlException';
        code = String.valueOf(problem.getDmlStatusCode(0));
    }
    Id target = p.Id;
    Integer instances = [SELECT COUNT() FROM ProcessInstance WHERE TargetObjectId=:target];
    Integer workitems = [SELECT COUNT() FROM ProcessInstanceWorkitem WHERE ProcessInstance.TargetObjectId=:target];
    Integer steps = [SELECT COUNT() FROM ProcessInstanceStep WHERE ProcessInstance.TargetObjectId=:target];
    observed.add(String.join(new List<String>{lookup,mode,String.valueOf(defs),kind,code,String.valueOf(instances),String.valueOf(workitems),String.valueOf(steps)},'|'));
}
