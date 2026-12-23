public without sharing class ZoneRelay {
    public interface Action {
        String save();
    }

    public static String relay(Action task) {
        return task.save();
    }

    public static String direct(List<SObject> rows) {
        String observed = '';
        try {
            insert rows;
            observed = 'SUCCESS';
        } catch (DmlException failure) {
            for (Integer i = 0; i < failure.getNumDml(); i++) {
                observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '/' + String.join(failure.getDmlFieldNames(i), ',') + ';';
            }
        }
        return observed;
    }
}
