List<String> rows = new List<String>();
for (String name : new List<String>{
    'ApprovalSubmissions',
    'ApprovalWorkItems',
    'AttachedContentDocuments',
    'Attachments',
    'CombinedAttachments',
    'ContactRequests',
    'ContentDocumentLinks',
    'DestinationFinanceTransactions',
    'DuplicateRecordItems',
    'FeedSubscriptionsForEntity',
    'FinanceBalanceSnapshots',
    'FinanceTransactions',
    'FlowOrchestrationWorkItems',
    'Notes',
    'NotesAndAttachments',
    'ParentFinanceTransactions',
    'ProcessExceptions',
    'ProcessInstances',
    'ProcessSteps',
    'RecordActionHistories',
    'RecordActions',
    'RecordAssociatedGroups',
    'Shares',
    'SourceFinanceTransactions',
    'TopicAssignments',
    'UserDefinedLabelAssignments'
}) {
    try {
        List<SObject> parents = Database.query('SELECT Id,(SELECT Id FROM ' + name + ') FROM LinkProbe__c');
        rows.add(name + '|ok|' + parents.size());
    } catch (Exception e) {
        rows.add(name + '|reject|' + e.getTypeName());
    }
}
rows.sort();
System.debug(LoggingLevel.ERROR, 'DIRECT_ROWS|' + JSON.serialize(rows));
