@IsTest static void triggerDml() {
    Account row = new Account(Name='Elm-mail-trigger');
    insert row;
    System.assert(false,'G6|'+[SELECT Description FROM Account WHERE Id=:row.Id].Description);
}
@IsTest static void allOrNone() {
    System.assert(false,'G6|'+JSON.serialize(ElmEmail.mixed()));
}
