public class FvAct {
    public class ActException extends Exception {}
    @InvocableMethod(label='FvAct') public static void call(List<String> kinds) {
        String k = kinds[0]; if (k == 'custom') throw new ActException('my text'); if (k == 'npe') { String s; s.length(); } if (k == 'dml') insert new FvOut__c(Name = 'x', OutPick__c = 'zzz'); if (k == 'query') { FvOut__c r = [SELECT Id FROM FvOut__c WHERE Name = 'never']; } if (k == 'argument') throw new IllegalArgumentException('arg');
    }
}
