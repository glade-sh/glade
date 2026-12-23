@IsTest
public with sharing class TemplateSharedProbe {
    public static Integer rowCount(String statement) {
        Integer seen = 0;
        for (SObject item : Database.query(statement)) {
            seen++;
        }
        return seen;
    }
}
