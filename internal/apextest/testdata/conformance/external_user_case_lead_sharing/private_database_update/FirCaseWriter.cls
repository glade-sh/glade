public with sharing class FirCaseWriter {
    public static String mixed(Id ownedId, Id hiddenId, Boolean allRows) {
        List<Case> patches = new List<Case>{new Case(Id=ownedId,Subject='Fir owned edited'),
            new Case(Id=hiddenId,Subject='Fir hidden edited')};
        try {
            List<String> observations = new List<String>();
            for (Database.SaveResult row : Database.update(patches, allRows, AccessLevel.USER_MODE)) {
                observations.add(row.isSuccess() ? 'ok' : String.valueOf(row.getErrors()[0].getStatusCode()));
            }
            return String.join(observations, '/');
        } catch (DmlException e) {
            return 'throw ' + e.getDmlStatusCode(0);
        }
    }
}
