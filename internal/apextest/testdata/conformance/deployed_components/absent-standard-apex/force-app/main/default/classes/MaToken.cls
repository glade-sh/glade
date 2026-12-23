public class MaToken {
  static void run() {
    Object a = AccountContactRelation.Roles;
    Object b = Schema.AccountContactRelation.Roles;
    Object c = Schema.SObjectType.AccountContactRelation.fields.Roles;
    Object d = AccountContactRelation.Roles.getDescribe();
    Object e = NavigationMenuItem.SObjectType.getDescribe();
    Map<Id, AccountContactRelation> m = new Map<Id, AccountContactRelation>([SELECT Id FROM AccountContactRelation]);
    m.values()[0].Roles = 'x';
  }
}
