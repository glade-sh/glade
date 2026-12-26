@IsTest
public with sharing class RvwBatch implements Database.Batchable<SObject> {
        Id u; Id a; Boolean boom; String ctor;
        public RvwBatch(Id u, Id a, Boolean boom) { this.u = u; this.a = a; this.boom = boom; ctor = RvwWho.who(u, a); System.debug('RVWRAN ctor ' + ctor); }
        String sees() {
            List<String> l = new List<String>();
            for (RvwNote__c n : [SELECT Info__c FROM RvwNote__c WHERE Name = 'own']) l.add(n.Info__c);
            l.sort();
            return String.join(l, ',');
        }
        void note(String phase) {
            String s = phase + ':who=' + RvwWho.who(u, a) + ' sees=' + sees();
            System.debug('RVWRAN ' + s);
            if (boom && phase == 'execute') throw new RvwLog.BoomException('RVWRAN ' + s);
            RvwLog.put(s);
        }
        public Iterable<SObject> start(Database.BatchableContext c) { RvwLog.put('ctor:who=' + ctor); note('start'); return new List<SObject>{ new Account(Name = 'x') }; }
        public void execute(Database.BatchableContext c, List<SObject> scope) { note('execute'); }
        public void finish(Database.BatchableContext c) { note('finish'); }
}
