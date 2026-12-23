Sfb__c r = new Sfb__c(Name = 'p'); insert r;
FeedItem f = new FeedItem(ParentId = r.Id, Body = 'hi'); insert f;
String o = '';
SObject row = Database.query('SELECT Id, Body FROM Sfb__Feed WHERE ParentId = \'' + r.Id + '\' AND Id = \'' + f.Id + '\'');
try { SObject n = Schema.getGlobalDescribe().get('Sfb__Feed').newSObject(); n.put('ParentId', r.Id); insert n; o += 'insert=ok'; } catch (Exception e) { o += 'insert=' + e.getTypeName() + ': ' + e.getMessage(); }
try { row.put('Body', 'x'); o += '|put=ok'; } catch (Exception e) { o += '|put=' + e.getTypeName() + ': ' + e.getMessage(); }
try { update row; o += '|update=ok'; } catch (Exception e) { o += '|update=' + e.getTypeName() + ': ' + e.getMessage(); }
try { delete row; o += '|delete=ok,left=' + [SELECT Id FROM FeedItem WHERE Id = :f.Id].size(); } catch (Exception e) { o += '|delete=' + e.getTypeName() + ': ' + e.getMessage(); }
System.assert(false, 'OUT:' + o);
