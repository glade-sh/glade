Map<String,Object> out = new Map<String,Object>();
Date today = Date.today();
List<Contact> seed = new List<Contact>{new Contact(LastName='old',Birthdate=today.addDays(-30)),new Contact(LastName='unset'),new Contact(LastName='now',Birthdate=today),new Contact(LastName='future',Birthdate=today.addDays(30))};
insert seed;
Set<Id> ids = new Map<Id,Contact>(seed).keySet();
out.put('static', [SELECT COUNT() FROM Contact WHERE Id IN :ids AND Birthdate = LAST_N_WEEKS:0]);
out.put('single', [SELECT COUNT() FROM Contact WHERE Birthdate = NEXT_N_WEEKS:0]);
out.put('and', [SELECT COUNT() FROM Contact WHERE Id IN :ids AND LastName = 'now' AND Birthdate = LAST_N_WEEKS:0]);
out.put('or', [SELECT COUNT() FROM Contact WHERE Id IN :ids AND (LastName = 'now' OR Birthdate = LAST_N_WEEKS:0)]);
out.put('not', [SELECT COUNT() FROM Contact WHERE Id IN :ids AND (NOT Birthdate = LAST_N_WEEKS:0)]);
for(String lit : new List<String>{'NEXT_N_DAYS:0','LAST_N_WEEKS:0','NEXT_N_WEEKS:0','LAST_N_MONTHS:0','NEXT_N_MONTHS:0','LAST_N_QUARTERS:0','NEXT_N_QUARTERS:0','LAST_N_YEARS:0','NEXT_N_YEARS:0','LAST_N_FISCAL_QUARTERS:0','NEXT_N_FISCAL_QUARTERS:0','LAST_N_FISCAL_YEARS:0','NEXT_N_FISCAL_YEARS:0'}) {
 List<Integer> counts=new List<Integer>();
 for(String op:new List<String>{'=','!=','<','<=','>','>='}) {
  try { counts.add(Database.countQuery('SELECT COUNT() FROM Contact WHERE Id IN :ids AND Birthdate '+op+' '+lit)); }
  catch(Exception e) { counts.add(-1); }
 }
 out.put(lit,counts);
}
