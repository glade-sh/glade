List<String> observed = new List<String>();
for (String variant : variants) {
    for (String mode : modes) {
        Boolean ownerRouting = variant == 'owner_wrong_type';
        SObject target = ownerRouting ? (SObject)new Account(Name='Gate owner') : (SObject)new GateRecord__c(Name='Gate manual');
        insert target;
        Approval.ProcessSubmitRequest request = new Approval.ProcessSubmitRequest();
        request.setObjectId(target.Id);
        request.setProcessDefinitionNameOrId(ownerRouting ? 'GateForeignReview' : 'GateManualReview');
        if (variant.endsWith('wrong_type')) request.setNextApproverIds(new Id[]{target.Id});
        if (variant == 'manual_current') request.setNextApproverIds(new Id[]{UserInfo.getUserId()});
        if (variant == 'manual_multiple') request.setNextApproverIds(new Id[]{UserInfo.getUserId(),UserInfo.getUserId()});
        Map<String,Object> envelope = new Map<String,Object>();
        try {
            Approval.ProcessResult result = Approval.process(request,mode == 'single_true');
            envelope.put('kind','result');
            envelope.put('success',result.isSuccess());
            envelope.put('instanceStatus',result.getInstanceStatus());
            envelope.put('entityMatches',result.getEntityId()==target.Id);
            List<Boolean> actors=null;
            if (result.getActorIds()!=null) {
                actors=new List<Boolean>();
                for(Id actor: result.getActorIds()) actors.add(actor==UserInfo.getUserId());
            }
            envelope.put('actorIsCurrent',actors);
            List<Object> errors=null;
            if (result.getErrors()!=null) {
                errors=new List<Object>();
                for (Database.Error e:result.getErrors()) errors.add(new Map<String,Object>{
                    'status'=>String.valueOf(e.getStatusCode()),'message'=>e.getMessage(),'fields'=>e.getFields()
                });
            }
            envelope.put('errors',errors);
        } catch(DmlException e) {
            envelope.put('kind','exception');
            envelope.put('type',e.getTypeName());
            envelope.put('message',e.getMessage());
            List<Object> errors=new List<Object>();
            for(Integer i=0;i<e.getNumDml();i++) errors.add(new Map<String,Object>{
                'status'=>String.valueOf(e.getDmlStatusCode(i)),'index'=>e.getDmlIndex(i),
                'message'=>e.getDmlMessage(i),'fields'=>e.getDmlFieldNames(i)
            });
            envelope.put('errors',errors);
        }
        Id targetId=target.Id;
        envelope.put('instances',[SELECT COUNT() FROM ProcessInstance WHERE TargetObjectId=:targetId]);
        envelope.put('workitems',[SELECT COUNT() FROM ProcessInstanceWorkitem WHERE ProcessInstance.TargetObjectId=:targetId]);
        envelope.put('steps',[SELECT COUNT() FROM ProcessInstanceStep WHERE ProcessInstance.TargetObjectId=:targetId]);
        String fullId=String.valueOf(targetId);
        observed.add(JSON.serialize(envelope).replace(fullId,'<target>').replace(fullId.substring(0,15),'<target>'));
    }
}
