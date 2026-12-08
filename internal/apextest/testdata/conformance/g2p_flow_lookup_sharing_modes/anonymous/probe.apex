Account account = new Account(Name='Flow anonymous');
insert account;
Map<String,Boolean> seen = new Map<String,Boolean>();
for (String mode : new List<String>{'Inherited','Shared','System'}) {
    Flow.Interview f = Flow.Interview.createInterview('Access'+mode, new Map<String,Object>{'targetId'=>String.valueOf(account.Id)});
    f.start();
    seen.put(mode, f.getVariableValue('outcome') != null);
}
System.assert(false,'OBSERVED|'+JSON.serialize(seen));
