public class G4LeadBindHelper {
    public static String outcome;

    public static String lookup(String clause) {
        String query = clause == 'order'
            ? 'SELECT Id FROM Lead ORDER BY LastTransferDate LIMIT 1'
            : 'SELECT Id FROM Lead WHERE LastTransferDate = null LIMIT 1';
        try {
            List<Lead> rows = Database.query(query);
            outcome = 'ok';
        } catch (QueryException e) {
            if (!e.getMessage().startsWith('No such column \'LastTransferDate\' on entity \'Lead\'.')) throw e;
            outcome = 'missing-column';
        }
        return 'G4ReviewLead';
    }
}
