Map<String,Object> out = new Map<String,Object>();
Date today = Date.today();
Map<String,Date> births = new Map<String,Date>{
 'old' => Date.newInstance(1900,1,1), 'before' => today.addDays(-15), 'last' => today.addDays(-8),
 'now' => today, 'next' => today.addDays(8), 'after' => today.addDays(15),
 'future' => Date.newInstance(2199,1,1), 'unset' => null
};
List<Contact> seed = new List<Contact>();
for(String label : births.keySet()) seed.add(new Contact(LastName=label,Birthdate=births.get(label)));
insert seed;
Set<Id> ids=new Map<Id,Contact>(seed).keySet();
for(String lit : new List<String>{'LAST_N_WEEKS:0','NEXT_N_WEEKS:0','N_WEEKS_AGO:0','LAST_N_DAYS:0','NEXT_N_DAYS:0','LAST_N_MONTHS:0','NEXT_N_MONTHS:0'}) {
 for(String op : (lit.endsWith('WEEKS:0') ? new List<String>{'=','!=','<','<=','>','>='} : new List<String>{'='})) {
  List<String> labels = new List<String>();
  List<String> instants = new List<String>();
  try {
   for(Contact c : Database.query('SELECT LastName FROM Contact WHERE Id IN :ids AND Birthdate '+op+' '+lit+' ORDER BY LastName')) labels.add(c.LastName);
   for(Contact c : Database.query('SELECT LastName FROM Contact WHERE Id IN :ids AND CreatedDate '+op+' '+lit+' ORDER BY LastName')) instants.add(c.LastName);
   out.put(lit+op, String.join(labels,',')+';'+String.join(instants,','));
  } catch (Exception e) {out.put(lit+op,e.getTypeName());}
 }
}
out.put('today',String.valueOf(today));
out.put('locale',UserInfo.getLocale());
out.put('tz',UserInfo.getTimeZone().getID());
