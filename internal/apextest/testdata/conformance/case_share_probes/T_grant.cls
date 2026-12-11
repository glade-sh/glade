@IsTest private class T_grant {
    static Profile sp() { return [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1]; }
    static User mk(String a, Id role) { return new User(Alias=a, Email=a+'@example.invalid', EmailEncodingKey='UTF-8', LastName='GpR3 '+a, LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=sp().Id, TimeZoneSidKey='America/Los_Angeles', UserRoleId=role, Username=a+'.'+UserInfo.getOrganizationId()+'.'+DateTime.now().getTime()+'@example.invalid'); }

  @IsTest static void probe() {
    String s = '';
    User adm = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
    UserRole boss, sub; User b, sb, o; Group q;
    System.runAs(adm) {
      boss = new UserRole(Name='GpR3 Boss', DeveloperName='GpR3Boss'); insert boss;
      sub = new UserRole(Name='GpR3 Sub', DeveloperName='GpR3Sub', ParentRoleId = boss.Id); insert sub;
      b = mk('gr3b', boss.Id); sb = mk('gr3s', sub.Id); o = mk('gr3o', null); insert new List<User>{b, sb, o};
      q = new Group(Name='GpR3 Q', DeveloperName='GpR3Q', Type='Queue'); insert q;
      insert new QueueSobject(QueueId = q.Id, SobjectType = 'Case');
    }
    Case cSub, cQ, cBoss;
    System.runAs(adm) {
      cSub = new Case(Subject='GpR3 sub', OwnerId = sb.Id); cQ = new Case(Subject='GpR3 q', OwnerId = q.Id); cBoss = new Case(Subject='GpR3 boss', OwnerId = b.Id);
      insert new List<Case>{cSub, cQ, cBoss};
    }
    Map<String, Id> ids = new Map<String, Id>{'sub' => cSub.Id, 'queue' => cQ.Id, 'boss' => cBoss.Id};
    Map<String, User> actors = new Map<String, User>{'boss' => b, 'sub' => sb, 'other' => o};
    for (String an : new List<String>{'boss', 'sub', 'other'}) {
      System.runAs(actors.get(an)) {
        for (String cn : new List<String>{'sub', 'queue', 'boss'}) {
          String k = an + '>' + cn + ' ';
          try { s += k + 'ins=' + Gp.sr(Database.insert(new List<CaseShare>{new CaseShare(CaseId = ids.get(cn), UserOrGroupId = adm.Id, CaseAccessLevel = 'Read', RowCause = 'Manual')}, false, AccessLevel.USER_MODE)); } catch (Exception e) { s += k + 'ins=' + Gp.ex(e); }
          try { Database.UpsertResult[] ur = Database.upsert(new List<CaseShare>{new CaseShare(CaseId = ids.get(cn), UserOrGroupId = o.Id, CaseAccessLevel = 'Edit', RowCause = 'Manual')}, false, AccessLevel.USER_MODE); s += ' ups=' + Gp.ur(ur); } catch (Exception e) { s += ' ups=' + Gp.ex(e); }
          try { upsert as user new CaseShare(CaseId = ids.get(cn), UserOrGroupId = sb.Id, CaseAccessLevel = 'Read', RowCause = 'Manual'); s += ' upsStmt=ok'; } catch (Exception e) { s += ' upsStmt=' + Gp.ex(e); }
          s += ' | ';
        }
      }
    }
    Gp.fin(s);
  }
}
