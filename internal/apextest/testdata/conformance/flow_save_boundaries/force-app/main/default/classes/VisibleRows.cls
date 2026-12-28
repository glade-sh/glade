public with sharing class VisibleRows {
    public static Integer countRows() { return [SELECT count() FROM Account WHERE Name='candidate']; }
}
