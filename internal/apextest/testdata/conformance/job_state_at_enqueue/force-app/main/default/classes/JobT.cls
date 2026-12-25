@IsTest
private class JobT {
    @IsTest static void queueable() {
        List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); System.enqueueJob(new JobQueue(s)); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void batch() {
        insert new List<Account>{ new Account(Name = 'one'), new Account(Name = 'two') }; List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); Database.executeBatch(new JobBatch(s), 10); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void batchStateful() {
        insert new List<Account>{ new Account(Name = 'one'), new Account(Name = 'two') }; List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); Database.executeBatch(new JobBatchStateful(s), 10); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void schedule() {
        List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); System.schedule('job state', '0 0 0 1 1 ? 2099', new JobSchedule(s)); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void future() {
        List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); JobFuture.run(l, l); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void queueableTwice() {
        List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); JobQueue q = new JobQueue(s); System.enqueueJob(q); s.add('x'); System.enqueueJob(q); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void directExecute() {
        List<String> l = new List<String>{ 'a' }; JobState.kept = l; JobState s = new JobState(l);
        Test.startTest(); new JobQueue(s).execute(null); l.add('b'); s.names.add('c'); s.record.Name += 'c'; Test.stopTest(); 
        System.assert(false, 'ROWS\nseen: ' + JobState.trail + '\ncaller: ' + String.join(l, '') + ' ' + String.join(s.names, '') + ' ' + s.record.Name);
    }
    @IsTest static void realQueueable() { insert new Account(Name = 'one'); List<String> l = new List<String>{ 'a' }; Test.startTest(); System.enqueueJob(new JobRealQueue(l)); l.add('b'); Test.stopTest(); String all = ''; for (Lead x : [SELECT Company, LastName FROM Lead ORDER BY Company]) { all += '\n' + x.Company + ': ' + x.LastName; } System.assert(false, 'ROWS\ncaller: ' + String.join(l, '') + all); }
    @IsTest static void realFuture() { insert new Account(Name = 'one'); List<String> l = new List<String>{ 'a' }; Test.startTest(); JobReal.later(l, l); l.add('b'); Test.stopTest(); String all = ''; for (Lead x : [SELECT Company, LastName FROM Lead ORDER BY Company]) { all += '\n' + x.Company + ': ' + x.LastName; } System.assert(false, 'ROWS\ncaller: ' + String.join(l, '') + all); }
    @IsTest static void realBatch() { insert new Account(Name = 'one'); List<String> l = new List<String>{ 'a' }; Test.startTest(); Database.executeBatch(new JobReal(l)); l.add('b'); Test.stopTest(); String all = ''; for (Lead x : [SELECT Company, LastName FROM Lead ORDER BY Company]) { all += '\n' + x.Company + ': ' + x.LastName; } System.assert(false, 'ROWS\ncaller: ' + String.join(l, '') + all); }
    @IsTest static void realSchedule() { insert new Account(Name = 'one'); List<String> l = new List<String>{ 'a' }; Test.startTest(); System.schedule('job real', '0 0 0 1 1 ? 2099', new JobReal(l)); l.add('b'); Test.stopTest(); String all = ''; for (Lead x : [SELECT Company, LastName FROM Lead ORDER BY Company]) { all += '\n' + x.Company + ': ' + x.LastName; } System.assert(false, 'ROWS\ncaller: ' + String.join(l, '') + all); }
}
