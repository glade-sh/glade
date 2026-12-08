@IsTest
public class ApprovalLookup {
    public static String submit(String accountName, String selector, Id submitter, Boolean partial) {
        Account target = new Account(Name=accountName);
        insert target;
        return submitInserted(target.Id, selector, submitter, partial);
    }

    public static String submitInserted(Id targetId, String selector, Id submitter, Boolean partial) {
        Approval.ProcessSubmitRequest request = new Approval.ProcessSubmitRequest();
        request.setObjectId(targetId);
        if (selector == 'definitionId' || selector == 'definitionId15' || selector == 'directId') {
            List<ProcessDefinition> defs = [
                SELECT Id FROM ProcessDefinition
                WHERE DeveloperName='My_Process' AND TableEnumOrId='Account' AND State='Active'
            ];
            if (defs.size() != 1) return 'prerequisite|active definition count=' + defs.size();
            String selectedId = String.valueOf(defs[0].Id);
            if (selector == 'directId') {
                request.setProcessDefinitionNameOrId(defs[0].Id);
            } else {
                request.setProcessDefinitionNameOrId(selector == 'definitionId15' ? selectedId.substring(0, 15) : selectedId);
            }
        } else if (selector != null) {
            request.setProcessDefinitionNameOrId(selector);
        }
        if (submitter != null) request.setSubmitterId(submitter);
        Approval.ProcessResult result;
        try {
            if (partial) result = Approval.process(request, false);
            else result = Approval.process(request);
        } catch (DmlException e) {
            String status = e.getNumDml() > 0 ? e.getDmlStatusCode(0) : null;
            return 'exception|' + e.getTypeName() + '|' + status + '|' + e.getMessage();
        } catch (Exception e) {
            return 'exception|' + e.getTypeName() + '|' + e.getMessage();
        }
        List<String> errors = new List<String>();
        if (result.getErrors() != null) {
            for (Database.Error problem : result.getErrors()) {
                errors.add(String.valueOf(problem.getStatusCode()) + ': ' + problem.getMessage());
            }
        }
        String count = result.getErrors() == null ? 'null' : String.valueOf(errors.size());
        String output = 'result|' + result.isSuccess() + '|errors=' + count + '|' + String.join(errors, ', ');
        output += '|instanceStatus=' + result.getInstanceStatus();
        if (result.isSuccess()) {
            Id instanceId = result.getInstanceId();
            ProcessInstance inst = [SELECT ProcessDefinitionId, SubmittedById FROM ProcessInstance WHERE Id=:instanceId];
            Id definitionId = inst.ProcessDefinitionId;
            ProcessDefinition def = [SELECT DeveloperName FROM ProcessDefinition WHERE Id=:definitionId];
            output += '|selected=' + def.DeveloperName;
            output += '|submitterMatches=' + (inst.SubmittedById == (submitter == null ? UserInfo.getUserId() : submitter));
            List<ProcessInstanceWorkitem> items = [SELECT ActorId FROM ProcessInstanceWorkitem WHERE ProcessInstanceId=:instanceId];
            output += '|workitems=' + items.size();
            if (items.size() == 1) output += '|actorIsOwner=' + (items[0].ActorId == UserInfo.getUserId());
        }
        return output;
    }
}
