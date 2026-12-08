public class TaskLinkProbe {
    private static void recordResult(String label, Database.SaveResult result) {
        System.debug('ROW|' + label + '|success=' + result.isSuccess() + '|errors=' + result.getErrors().size());
        for (Database.Error e : result.getErrors()) {
            System.debug('ROW|' + label + '|' + e.getStatusCode() + '|' + e.getFields() + '|' + e.getMessage());
        }
        if (result.isSuccess()) {
            Id rowId = result.getId();
            AssessmentTask stored = [SELECT TaskType FROM AssessmentTask WHERE Id = :rowId];
            System.debug('ROW|' + label + '|storedType=' + stored.TaskType);
        }
    }

    public static void run() {
        Schema.Location place = new Schema.Location(Name='Synthetic place', LocationType='Site');
        insert place;
        Visit visit = new Visit(PlaceId=place.Id, PlannedVisitStartTime=System.now());
        insert visit;
        AssessmentTaskDefinition definition = new AssessmentTaskDefinition(Name='Synthetic definition', TaskType='Other');
        insert definition;
        definition = [SELECT Id, TaskType FROM AssessmentTaskDefinition WHERE Id = :definition.Id];
        System.debug('ROW|setup|visitSaved=' + (visit.Id != null) + '|definitionType=' + definition.TaskType);

        AssessmentTask candidate = new AssessmentTask(
            Name='Synthetic task', ParentId=visit.Id, AssessmentTaskDefinitionId=definition.Id
        );
        Schema.SObjectField taskType = AssessmentTask.SObjectType.getDescribe().fields.getMap().get('TaskType');
        System.debug('ROW|TaskType|createable=' + taskType.getDescribe().isCreateable()
            + '|nillable=' + taskType.getDescribe().isNillable());

        Database.SaveResult implicitResult = Database.insert(candidate, false);
        recordResult('implicit', implicitResult);
        AssessmentTask explicitTask = candidate.clone(false, false, false, false);
        if (taskType != null && taskType.getDescribe().isCreateable()) {
            explicitTask.put('TaskType', definition.TaskType);
            Database.SaveResult explicitResult = Database.insert(explicitTask, false);
            recordResult('explicit', explicitResult);
        }
        recordResult('visitOnly', Database.insert(new AssessmentTask(Name='Synthetic task', ParentId=visit.Id), false));
        recordResult('definitionOnly', Database.insert(new AssessmentTask(Name='Synthetic task', AssessmentTaskDefinitionId=definition.Id), false));
        recordResult('explicitNull', Database.insert(new AssessmentTask(Name='Synthetic task', ParentId=visit.Id, AssessmentTaskDefinitionId=definition.Id, TaskType=null), false));
        recordResult('explicitDifferent', Database.insert(new AssessmentTask(Name='Synthetic task', ParentId=visit.Id, AssessmentTaskDefinitionId=definition.Id, TaskType='InventoryCheck'), false));
        AssessmentTaskDefinition alternate = new AssessmentTaskDefinition(Name='Synthetic alternate', TaskType='InventoryCheck');
        insert alternate;
        recordResult('alternate', Database.insert(new AssessmentTask(Name='Synthetic task', ParentId=visit.Id, AssessmentTaskDefinitionId=alternate.Id), false));
        // Exercise each active retail value and a value outside the restricted picklist.
        for (String input : new List<String>{
            'InventoryCheck', 'PlanogramCheck', 'PromotionCheck', 'ConductInStoreSurveys',
            'PlaceOrder', 'RecordAction', 'Other', 'Task', 'SignatureTask', 'DeliveryTask',
            'ComponentTask', 'SyntheticInvalid'
        }) {
            AssessmentTask task = new AssessmentTask(
                Name='Synthetic boundary', ParentId=visit.Id,
                AssessmentTaskDefinitionId=definition.Id, TaskType=input
            );
            recordResult('input.' + input, Database.insert(task, false));
        }
        recordResult('explicitWithoutDefinition', Database.insert(new AssessmentTask(
            Name='Synthetic boundary', ParentId=visit.Id, TaskType='InventoryCheck'
        ), false));
    }
}
