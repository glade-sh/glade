@IsTest private class CaseTieEdgeTest {
    static final String B = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name';
    @IsTest static void presortedHeap() {
        Set<Id> dup = CaseTieKit.accounts(new List<String>{'m','m','m','m','m','m','m'}, 'Name');
        String out = 'dupL3=' + CaseTieKit.run(B + ' LIMIT 3', dup) + ' dupL3d=' + CaseTieKit.run(B + ' DESC LIMIT 3', dup);
        System.assert(false, 'presortedHeap ' + out);
    }
    @IsTest static void presortedTiesHeap() {
        Set<Id> ids = CaseTieKit.accounts(new List<String>{'a','A','b','B','c','C','d'}, 'Name');
        System.assert(false, 'presortedTiesHeap l2=' + CaseTieKit.run(B + ' LIMIT 2', ids) + ' l3=' + CaseTieKit.run(B + ' LIMIT 3', ids) + ' l2d=' + CaseTieKit.run(B + ' DESC LIMIT 2', ids));
    }
    @IsTest static void offsetOnly() {
        Set<Id> ids = CaseTieKit.accounts(new List<String>{'b','B','a','A','SERVICE','Service','service'}, 'Name');
        System.assert(false, 'offsetOnly o2=' + CaseTieKit.run(B + ' OFFSET 2', ids) + ' o2d=' + CaseTieKit.run(B + ' DESC OFFSET 2', ids));
    }
}
