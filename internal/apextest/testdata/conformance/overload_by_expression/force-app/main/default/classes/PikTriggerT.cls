@IsTest
private class PikTriggerT {
    static void run(String how) {
        Account a = new Account(Name = 'p');
        insert a;
        PikRun.rows = 'ROWS';
        PikRun.records = how;
        update a;
        System.assert(false, PikRun.rows);
    }
    @IsTest
    static void body() {
        run('body');
    }
    @IsTest
    static void calledClass() {
        run('class');
    }
    @IsTest
    static void givenToAClass() {
        run('given');
    }
}
