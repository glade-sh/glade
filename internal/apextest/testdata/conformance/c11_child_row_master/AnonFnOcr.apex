void f(SObject r){ update r; }
void fu(SObject r){ update as user r; }
void g(SObject r){ upsert r; }
class H { void f(SObject r){ update r; } }
String z='';
Opportunity a=new Opportunity(Name='a',StageName='Prospecting',CloseDate=Date.today()); insert a; Contact c=new Contact(LastName='c'); insert c; insert new OpportunityContactRole(OpportunityId=a.Id,ContactId=c.Id,Role='x'); Id one=a.Id;
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); update got; z+='top=ok | '; }catch(Exception e2){ z+='top='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); f(got); z+='fn=ok | '; }catch(Exception e2){ z+='fn='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); fu(got); z+='fnuser=ok | '; }catch(Exception e2){ z+='fnuser='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); g(got); z+='fnups=ok | '; }catch(Exception e2){ z+='fnups='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); new H().f(got); z+='local=ok | '; }catch(Exception e2){ z+='local='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); T7MCall.upd(got); z+='cls=ok | '; }catch(Exception e2){ z+='cls='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
try{ SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Role FROM OpportunityContactRoles) FROM Opportunity WHERE Id=:one')[0]).getSObjects('OpportunityContactRoles')[0]; got.put('Role','q'); T7MCall.ups(got); z+='clsups=ok | '; }catch(Exception e2){ z+='clsups='+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
System.assert(false,z);
