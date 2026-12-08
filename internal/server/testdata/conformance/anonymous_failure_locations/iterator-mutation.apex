class P { public List<String> rows = new List<String>();
  public void out(String id, Object v) { rows.add('P|' + id + '|' + String.valueOf(v)); }
  public void err(String id, Exception e) { rows.add('P|' + id + '|EXC|' + e.getTypeName() + '|' + e.getMessage()); }
}
P pq = new P();
try{Object r;List<Integer> x=new List<Integer>{1,2}; Iterator<Integer> it=x.iterator(); x.add(3); r=it.next(); pq.out('R231',r);}catch(Exception e){pq.err('R231',e);}
class FamilyProbeTransportException extends Exception {}
throw new FamilyProbeTransportException('GLADE_FAMILY_ROWS|' + JSON.serialize(pq.rows));
