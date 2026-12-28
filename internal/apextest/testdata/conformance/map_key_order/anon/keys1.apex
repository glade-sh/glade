String o = '';
for (String doc : new List<String>{ '{"targetObjectId":null,"statusCode":"A","message":"m","fields":[]}', '{"z":1,"a":2,"m":3,"B":4,"A":5}', '{"beta":1,"alpha":2}', '{"b":{"d":1,"c":2},"a":[{"f":1,"e":2}]}', '{"k10":1,"k9":2,"k1":3,"k2":4,"k11":5,"k3":6,"k4":7,"k5":8,"k6":9,"k7":10,"k8":11,"k0":12}' }) {
  Map<String,Object> m = (Map<String,Object>) JSON.deserializeUntyped(doc);
  List<String> walk = new List<String>();
  for (String k : m.keySet()) walk.add(k);
  o += 'keys=' + m.keySet() + '\nwalk=' + walk + '\nvalues=' + m.values() + '\nmap=' + m + '\njson=' + JSON.serialize(m) + '\njsonKeys=' + JSON.serialize(m.keySet()) + '\n';
}
System.assert(false, 'R|' + o);
