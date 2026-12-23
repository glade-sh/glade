@IsTest private class LkmProbeTest {
    static String errs(DmlException e) {
        String s = 'n=' + e.getNumDml();
        for (Integer i = 0; i < e.getNumDml(); i++) {
            s += ';' + e.getDmlIndex(i) + ':' + e.getDmlType(i) + ':' + String.join(e.getDmlFieldNames(i), ',') + ':' + e.getDmlMessage(i);
        }
        return s;
    }
    static String ins(SObject row) {
        try { insert row; return 'ok'; } catch (DmlException e) { return errs(e); } catch (Exception e) { return 'EX ' + e.getTypeName() + ':' + e.getMessage(); }
    }
    static void obs(String name) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(name.toLowerCase());
        if (t == null) { System.assert(false, 'OBS|' + name + '|absent'); return; }
        Schema.DescribeSObjectResult d = t.getDescribe();
        Map<String, Schema.SObjectField> fields = d.fields.getMap();
        SObject row = t.newSObject(null, true);
        Map<String, Object> values = row.getPopulatedFieldsAsMap();
        List<String> names = new List<String>(values.keySet());
        names.sort();
        List<String> loaded = new List<String>();
        for (String n : names) {
            if (fields.get(n) == null) { loaded.add(n + '=' + values.get(n) + '/undescribed'); continue; }
            Schema.DescribeFieldResult f = fields.get(n).getDescribe();
            loaded.add(n + '=' + values.get(n) + '/c' + f.isCreateable() + '/u' + f.isUpdateable() + '/' + f.getType());
        }
        List<String> all = new List<String>(fields.keySet());
        all.sort();
        List<String> req = new List<String>();
        List<String> refs = new List<String>();
        for (String k : all) {
            Schema.DescribeFieldResult f = fields.get(k).getDescribe();
            if (f.isCreateable() && !f.isNillable() && !f.isDefaultedOnCreate()) req.add(f.getName() + ':' + f.getType());
            if (f.getType() == Schema.DisplayType.REFERENCE && f.isCreateable()) {
                List<Schema.SObjectType> targets = f.getReferenceTo();
                String ts = '';
                for (Integer i = 0; i < targets.size() && i < 3; i++) ts += (i > 0 ? '+' : '') + String.valueOf(targets[i]);
                refs.add(f.getName() + ':np' + f.isNamePointing() + ':n' + f.isNillable() + ':' + targets.size() + ':' + ts);
            }
        }
        String loadedInsert = ins(t.newSObject(null, true));
        String plainInsert = ins(t.newSObject());
        System.assert(false, 'OBS|' + name + '|oc' + d.isCreateable() + '/ou' + d.isUpdateable() + '/od' + d.isDeletable() + '/oq' + d.isQueryable()
            + '|loaded=' + String.join(loaded, ',') + '|req=' + String.join(req, ',') + '|refs=' + String.join(refs, ',')
            + '|loadedInsert=' + loadedInsert + '|plainInsert=' + plainInsert);
    }
    @IsTest static void o_CampaignMember() { obs('CampaignMember'); }
    @IsTest static void o_ContentWorkspace() { obs('ContentWorkspace'); }
    @IsTest static void o_ContentWorkspacePermission() { obs('ContentWorkspacePermission'); }
    @IsTest static void o_ContentWorkspaceMember() { obs('ContentWorkspaceMember'); }
    @IsTest static void o_ContentAsset() { obs('ContentAsset'); }
    @IsTest static void o_DevopsEnvDeployment() { obs('DevopsEnvDeployment'); }
    @IsTest static void o_DevopsEnvDeploymentMbr() { obs('DevopsEnvDeploymentMbr'); }
    @IsTest static void o_DevopsEnvironment() { obs('DevopsEnvironment'); }
    @IsTest static void o_DevopsRequestInfo() { obs('DevopsRequestInfo'); }
    @IsTest static void o_Event() { obs('Event'); }
    @IsTest static void o_MaintenancePlan() { obs('MaintenancePlan'); }
    @IsTest static void o_MaintenanceWorkRule() { obs('MaintenanceWorkRule'); }
    @IsTest static void o_MaintenanceAsset() { obs('MaintenanceAsset'); }
    @IsTest static void o_ProductTransfer() { obs('ProductTransfer'); }
    @IsTest static void o_Swarm() { obs('Swarm'); }
    @IsTest static void o_SwarmMember() { obs('SwarmMember'); }
    @IsTest static void o_CollaborationRoom() { obs('CollaborationRoom'); }
    @IsTest static void o_WorkOrder() { obs('WorkOrder'); }
    @IsTest static void o_WorkOrderLineItem() { obs('WorkOrderLineItem'); }
    @IsTest static void o_WorkforceCapacity() { obs('WorkforceCapacity'); }
    @IsTest static void o_WorkforceCapacityUnit() { obs('WorkforceCapacityUnit'); }
    @IsTest static void o_Workload() { obs('Workload'); }
    @IsTest static void o_WorkDemographic() { obs('WorkDemographic'); }
    @IsTest static void o_Recommendation() { obs('Recommendation'); }
    @IsTest static void o_Group() { obs('Group'); }
    @IsTest static void o_User() { obs('User'); }
    @IsTest static void o_Contact() { obs('Contact'); }
    @IsTest static void o_Lead() { obs('Lead'); }
    @IsTest static void o_Account() { obs('Account'); }
    @IsTest static void o_LiveChatTranscript() { obs('LiveChatTranscript'); }
    @IsTest static void o_LiveChatTranscriptEvent() { obs('LiveChatTranscriptEvent'); }
    @IsTest static void o_LiveChatVisitor() { obs('LiveChatVisitor'); }
    @IsTest static void o_FeedComment() { obs('FeedComment'); }
    @IsTest static void o_FeedItem() { obs('FeedItem'); }
    @IsTest static void o_WorkThanks() { obs('WorkThanks'); }
    @IsTest static void o_PermissionSetGroup() { obs('PermissionSetGroup'); }
    @IsTest static void o_PermissionSetAssignment() { obs('PermissionSetAssignment'); }
    @IsTest static void o_PermissionSet() { obs('PermissionSet'); }
    @IsTest static void o_EmailTemplate() { obs('EmailTemplate'); }
    @IsTest static void o_EmailMessage() { obs('EmailMessage'); }
    @IsTest static void o_MessagingChannel() { obs('MessagingChannel'); }
    @IsTest static void o_MessagingEndUser() { obs('MessagingEndUser'); }
    @IsTest static void o_MessagingSession() { obs('MessagingSession'); }
    @IsTest static void o_FlowOrchestrationWorkItem() { obs('FlowOrchestrationWorkItem'); }
    @IsTest static void o_ThreatDetectionFeedback() { obs('ThreatDetectionFeedback'); }
    @IsTest static void o_ServiceResource() { obs('ServiceResource'); }
    @IsTest static void o_PayGroup() { obs('PayGroup'); }
    @IsTest static void o_Shipment() { obs('Shipment'); }
    @IsTest static void o_Expense() { obs('Expense'); }
    @IsTest static void o_TimeSheet() { obs('TimeSheet'); }
    @IsTest static void o_TimeSheetEntry() { obs('TimeSheetEntry'); }
    @IsTest static void o_ProductRequest() { obs('ProductRequest'); }
    @IsTest static void o_ProductRequestLineItem() { obs('ProductRequestLineItem'); }
    @IsTest static void o_WorkPlan() { obs('WorkPlan'); }
    @IsTest static void o_ExternalEventMapping() { obs('ExternalEventMapping'); }
    @IsTest static void o_OutgoingEmailRelation() { obs('OutgoingEmailRelation'); }
    @IsTest static void o_ProductConsumed() { obs('ProductConsumed'); }
    @IsTest static void o_ProductItem() { obs('ProductItem'); }
    @IsTest static void o_ReturnOrder() { obs('ReturnOrder'); }
    @IsTest static void o_ReturnOrderLineItem() { obs('ReturnOrderLineItem'); }
    @IsTest static void o_ServiceTerritory() { obs('ServiceTerritory'); }
    @IsTest static void o_ServiceContract() { obs('ServiceContract'); }
    @IsTest static void o_Entitlement() { obs('Entitlement'); }
    @IsTest static void o_Location() { obs('Location'); }
    @IsTest static void o_WorkType() { obs('WorkType'); }
    @IsTest static void o_ShiftTemplate() { obs('ShiftTemplate'); }
    @IsTest static void o_Product2() { obs('Product2'); }
    @IsTest static void o_Asset() { obs('Asset'); }
    @IsTest static void o_Case() { obs('Case'); }
    @IsTest static void o_Opportunity() { obs('Opportunity'); }
    @IsTest static void o_ContentVersion() { obs('ContentVersion'); }
    @IsTest static void o_OperatingHours() { obs('OperatingHours'); }
    @IsTest static void o_Pricebook2() { obs('Pricebook2'); }
    @IsTest static void o_PricebookEntry() { obs('PricebookEntry'); }
    @IsTest static void o_ProductServiceCampaign() { obs('ProductServiceCampaign'); }
    @IsTest static void o_ProductServiceCampaignItem() { obs('ProductServiceCampaignItem'); }
    @IsTest static void o_ServiceAppointment() { obs('ServiceAppointment'); }
    @IsTest static void o_UserRole() { obs('UserRole'); }
}
