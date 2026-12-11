public class RidgeProbeState {
    public static Integer visits = 0;
    public static String resultOf(Database.UpsertResult row) {
        if (row.isSuccess()) return 'ok:' + row.isCreated();
        Database.Error reason = row.getErrors()[0];
        return String.valueOf(reason.getStatusCode()) + ':' + row.isCreated() + ':' + reason.getMessage();
    }
}
