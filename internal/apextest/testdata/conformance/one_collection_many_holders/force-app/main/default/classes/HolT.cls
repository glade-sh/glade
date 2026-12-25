@IsTest
private class HolT {
    static List<String> lines = new List<String>();
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    @IsTest static void listAdd() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'add')); } done(); }
    @IsTest static void listRemove() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'remove')); } done(); }
    @IsTest static void listClear() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'clear')); } done(); }
    @IsTest static void listAddAll() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'addAll')); } done(); }
    @IsTest static void listSort() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'sort')); } done(); }
    @IsTest static void listIndex() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'index')); } done(); }
    @IsTest static void listSet() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'set')); } done(); }
    @IsTest static void listInsert() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'insert')); } done(); }
    @IsTest static void listNewOne() { for (String path : new List<String>{ 'parameter', 'object', 'iterable', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolList.run(path, 'newOne')); } done(); }
    @IsTest static void setAdd() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolSet.run(path, 'add')); } done(); }
    @IsTest static void setRemove() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolSet.run(path, 'remove')); } done(); }
    @IsTest static void setClear() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolSet.run(path, 'clear')); } done(); }
    @IsTest static void setAddAll() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolSet.run(path, 'addAll')); } done(); }
    @IsTest static void setRetainAll() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolSet.run(path, 'retainAll')); } done(); }
    @IsTest static void setNewOne() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolSet.run(path, 'newOne')); } done(); }
    @IsTest static void mapPut() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolMap.run(path, 'put')); } done(); }
    @IsTest static void mapOverwrite() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolMap.run(path, 'overwrite')); } done(); }
    @IsTest static void mapRemove() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolMap.run(path, 'remove')); } done(); }
    @IsTest static void mapClear() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolMap.run(path, 'clear')); } done(); }
    @IsTest static void mapPutAll() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolMap.run(path, 'putAll')); } done(); }
    @IsTest static void mapNewOne() { for (String path : new List<String>{ 'parameter', 'object', 'static', 'staticObject', 'field', 'fieldObject', 'property', 'mapValue', 'mapObject', 'nested', 'innerField' }) { lines.add(path + ': ' + HolMap.run(path, 'newOne')); } done(); }
    @IsTest static void rows() {
        lines.add('addAsAccount: ' + HolRows.run('addAccount')); lines.add('addAsRecord: ' + HolRows.run('addRecord')); lines.add('fieldWrite: ' + HolRows.run('fieldWrite')); lines.add('put: ' + HolRows.run('put')); lines.add('sort: ' + HolRows.run('sort')); lines.add('replaceRow: ' + HolRows.run('replaceRow')); lines.add('clear: ' + HolRows.run('clear')); done();
    }
    @IsTest static void job() {
        List<Integer> outside = new List<Integer>{ 1, 2 }; HolJob.kept = outside; HolJob job = new HolJob(outside);
        Test.startTest(); System.enqueueJob(job); outside.add(5); Test.stopTest();
        lines.add('in the job: ' + HolJob.trail); lines.add('outside: ' + outside + ' static ' + HolJob.kept + ' first ' + job.first + ' second ' + job.second); done();
    }
    @IsTest static void batch() {
        insert new Account(Name = 'one'); List<Integer> outside = new List<Integer>{ 1, 2 }; HolBatch job = new HolBatch(outside);
        Test.startTest(); Database.executeBatch(job); outside.add(5); Test.stopTest();
        lines.add('in the batch: ' + HolJob.trail); lines.add('outside: ' + outside + ' first ' + job.first + ' second ' + job.second); done();
    }
    @IsTest static void triggerAdds() {
        HolJob.kept = new List<Integer>(); HolJob.rows = new List<HolRow__c>{ new HolRow__c(Name = 'adds') }; HolJob.active = true;
        try { insert HolJob.rows; lines.add('insert: ' + HolJob.trail); } catch (DmlException e) { lines.add('insert: ' + (e.getMessage().contains('System.FinalException: Collection is read-only') ? 'FinalException, not caught in the trigger' : e.getMessage())); } done();
    }
    @IsTest static void inTrigger() {
        List<Integer> outside = new List<Integer>{ 1 }; HolJob.kept = outside; HolJob.keptObject = outside; Map<String, List<Integer>> named = new Map<String, List<Integer>>{ 'k' => outside };
        List<HolRow__c> given = new List<HolRow__c>{ new HolRow__c(Name = 'a') }; HolJob.rows = given; HolJob.active = true;
        insert given;
        lines.add('numbers: ' + outside + ' ' + HolJob.kept + ' ' + HolJob.keptObject + ' ' + named); lines.add('rows outside: ' + given[0].Name + ' ' + given.size() + ' ' + HolJob.rows.size()); lines.add('in the trigger: ' + HolJob.trail);
        lines.add('trigger list kept: ' + HolJob.triggerRows.size() + ' ' + HolJob.triggerRows[0].Name + ' same ' + (HolJob.triggerRows === given)); done();
    }
}
