public class MaRel {
  static void loop(Account a) {
    for (AccountContactRelation r : a.AccountContactRelations) { String s = r.Roles; }
  }
  static void size(Account a) {
    if (a.AccountContactRelations != null && a.AccountContactRelations.size() > 0) { a.Name = 'x'; }
  }
  static void index(Account a) {
    Id c = a.AccountContactRelations[0].ContactId;
    Object o = a.AccountContactRelations;
    a.Name = a.AccountContactRelations[0].Contact.Name;
  }
  static void nested(Contact c) {
    Integer n = c.Account.AccountContactRelations.size();
  }
}
