List<String> l = new List<String>{ 'a' };
System.enqueueJob(new JobRealQueue(l));
JobReal.later(l, l);
l.add('b');
Database.executeBatch(new JobReal(l));
l.add('c');
insert new Lead(Company = 'caller', LastName = String.join(l, ''));
