Map<String, List<Boolean>> seen = new Map<String, List<Boolean>>();
for (String mode : new List<String>{'Inherited','Shared','System'}) {
    List<Boolean> results = new List<Boolean>();
    for (String targetId : new List<String>{'OWNED_ACCOUNT_ID', 'HIDDEN_ACCOUNT_ID'}) {
        Flow.Interview f = Flow.Interview.createInterview('Access'+mode, new Map<String,Object>{'targetId'=>targetId});
        f.start();
        results.add(f.getVariableValue('outcome') != null);
    }
    seen.put(mode, results);
}
System.assert(false,'OBSERVED|'+JSON.serialize(seen));
