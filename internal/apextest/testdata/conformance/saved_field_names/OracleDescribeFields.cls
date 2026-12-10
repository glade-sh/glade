@IsTest
public class OracleDescribeFields {
    public static void probe(String objectName) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName.toLowerCase());
        if (token == null) {
            System.debug(LoggingLevel.ERROR, 'FIELD-NAMES|' + JSON.serialize('absent'));
            return;
        }
        List<String> names = new List<String>();
        for (Schema.SObjectField field : token.getDescribe().fields.getMap().values()) {
            names.add(field.getDescribe().getName());
        }
        names.sort();
        System.debug(LoggingLevel.ERROR, 'FIELD-NAMES|' + JSON.serialize(names.size()));
        for (Integer i = 0; i < names.size(); i += 20) {
            List<String> chunk = new List<String>();
            for (Integer j = i; j < names.size() && j < i + 20; j++) chunk.add(names[j]);
            System.debug(LoggingLevel.ERROR, 'FIELD-NAMES|' + JSON.serialize(chunk));
        }
    }
}
