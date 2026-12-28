String answers = 'ROWS';
for (String op : new List<String>{'Create','Update','Delete'}) {
    answers += SaveTrace.observe(op,1,false);
    answers += SaveTrace.observe(op,1,true);
    answers += SaveTrace.observe(op,201,false);
}
System.assert(false, answers);
