@IsTest
public without sharing class TemplateReadRelay {
    public static Integer rowCount(String statement) {
        return TemplateReadProbe.rowCount(statement);
    }
}
