@IsTest private class T_share_edit {
    static Profile sp() { return [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1]; }
    static User mk(String a, Id role) { return new User(Alias=a, Email=a+'@example.invalid', EmailEncodingKey='UTF-8', LastName='GpR3 '+a, LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=sp().Id, TimeZoneSidKey='America/Los_Angeles', UserRoleId=role, Username=a+'.'+UserInfo.getOrganizationId()+'.'+DateTime.now().getTime()+'@example.invalid'); }

  @IsTest static void probe() {
    String s = '';
    User adm = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
    User u1; Case c;
    System.runAs(adm) { u1 = mk('gr3u1', null); insert u1; }
    c = new Case(Subject='GpR3 share', Status='New', Origin='Phone'); insert c;
    try { insert new CaseShare(CaseId=c.Id, UserOrGroupId=u1.Id, CaseAccessLevel='Edit', RowCause='Manual'); s += 'grant=ok'; }
    catch (Exception e) { s += 'grant=' + Gp.ex(e); }
    UserRecordAccess ura; try { ura = [SELECT RecordId, HasReadAccess, HasEditAccess, HasDeleteAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :u1.Id AND RecordId = :c.Id]; s += ' ura=' + ura.HasReadAccess + ',' + ura.HasEditAccess + ',' + ura.HasDeleteAccess + ',' + ura.MaxAccessLevel; } catch (Exception e) { s += ' ura=' + Gp.ex(e); }
    s += ' shares=' + [SELECT count() FROM CaseShare WHERE CaseId = :c.Id AND RowCause='Manual'];
    System.runAs(u1) {
      try { s += ' visible=' + [SELECT count() FROM Case WHERE Id = :c.Id]; } catch (Exception e) { s += ' visible=' + Gp.ex(e); }
      try { Case r = [SELECT Id, Subject, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess FROM Case WHERE Id = :c.Id]; s += ' rel=' + r.UserRecordAccess.HasReadAccess + ',' + r.UserRecordAccess.HasEditAccess; } catch (Exception e) { s += ' rel=' + Gp.ex(e); }
      try { List<CaseShare> cs = [SELECT CaseId, CaseAccessLevel, RowCause, Case.Subject FROM CaseShare WHERE CaseId = :c.Id AND RowCause='Manual']; s += ' relq=' + cs.size() + (cs.isEmpty() ? '' : ':' + cs[0].CaseAccessLevel + ':' + cs[0].Case.Subject); } catch (Exception e) { s += ' relq=' + Gp.ex(e); }
      try { update new Case(Id = c.Id, Subject = 'GpR3 changed'); s += ' upd=ok'; } catch (Exception e) { s += ' upd=' + Gp.ex(e); }
      try { Database.SaveResult sr = Database.update(new Case(Id = c.Id, Priority = 'High'), false, AccessLevel.USER_MODE); s += ' updUM=' + Gp.sr(new List<Database.SaveResult>{sr}); } catch (Exception e) { s += ' updUM=' + Gp.ex(e); }
    }
    Gp.fin(s);
  }
}
