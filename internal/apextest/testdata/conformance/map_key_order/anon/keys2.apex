String o = '';
Map<String,Object> m = new Map<String,Object>{ 'targetObjectId' => 1, 'statusCode' => 2, 'message' => 3, 'fields' => 4 };
Map<String,Integer> t = new Map<String,Integer>(); t.put('z', 1); t.put('a', 2); t.put('m', 3);
for (Map<String,Object> x : new List<Map<String,Object>>{ m }) { List<String> walk = new List<String>(); for (String k : x.keySet()) walk.add(k); o += 'keys=' + x.keySet() + '\nwalk=' + walk + '\nvalues=' + x.values() + '\nmap=' + x + '\njson=' + JSON.serialize(x) + '\njsonKeys=' + JSON.serialize(x.keySet()) + '\n'; }
List<String> w2 = new List<String>(); for (String k : t.keySet()) w2.add(k);
o += 'tkeys=' + t.keySet() + '\ntwalk=' + w2 + '\ntvalues=' + t.values() + '\ntmap=' + t + '\ntjson=' + JSON.serialize(t) + '\n';
System.assert(false, 'R|' + o);
