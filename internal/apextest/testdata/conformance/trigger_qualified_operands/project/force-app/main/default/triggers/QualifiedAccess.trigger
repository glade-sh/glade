trigger QualifiedAccess on Contact (before insert) {
    String word = Trigger.new[0].LastName;
    Integer num = 5;
    List<String> words = new List<String>{word};
    if (word == 'plain') {
        System.assertEquals('plain', word);
    }
    if (word == 'first') {
        System.assertEquals('first', this.word);
    }
    if (word == 'reverseOrder') {
        System.assertEquals(this.word, 'reverseOrder');
    }
    if (word == 'readNumber') {
        System.assertEquals(5, this.num);
    }
    if (word == 'copyValue') {
        Object copy = this.word; System.assertEquals('copyValue', copy);
    }
    if (word == 'readAfterCopy') {
        String copy = this.word; System.assertEquals('readAfterCopy', word);
    }
    if (word == 'bareReceiver') {
        Object receiver = this; System.assertNotEquals(null, receiver);
    }
    if (word == 'writeOnly') {
        this.word = 'different';
    }
    if (word == 'writeRead') {
        this.word = 'different'; System.assertEquals('different', word);
    }
    if (word == 'writeNumber') {
        this.num = 7; System.assertEquals(7, num);
    }
    if (word == 'addNumber') {
        this.num += 2; System.assertEquals(7, num);
    }
    if (word == 'postNumber') {
        this.num++; System.assertEquals(6, num);
    }
    if (word == 'plainBind') {
        List<Contact> matches = [SELECT Id FROM Contact WHERE LastName = :word]; System.assertEquals(0, matches.size());
    }
    if (word == 'bindText') {
        List<Contact> matches = [SELECT Id FROM Contact WHERE LastName = :ThIs.word]; System.assertEquals(0, matches.size());
    }
    if (word == 'bindNumber') {
        List<Account> matches = [SELECT Id FROM Account WHERE NumberOfEmployees = :this.num]; System.assertEquals(0, matches.size());
    }
    if (word == 'bindInList') {
        List<Contact> matches = [SELECT Id FROM Contact WHERE LastName IN :this.words]; System.assertEquals(0, matches.size());
    }
}
