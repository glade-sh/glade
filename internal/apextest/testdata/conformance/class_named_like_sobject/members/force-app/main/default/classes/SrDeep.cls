public class SrDeep {
    void f(Schema.Account a, List<Schema.Account> xs) {
        Object o = xs[0].CreatedBy.Profile.Name;
        o = a.Owner?.Profile?.Name;
        o = xs[0].Owner.UserRole.Name;
        o = xs[0].Owner.Manager.LastName;
        o = xs[0].Owner.Manager?.Manager?.LastName;
    }
}
