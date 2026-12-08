public without sharing class NbG3P27FetchVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P27FetchVERSIONWork.seed();
            result = 'names=' + JSON.serialize(NbG3P27FetchVERSIONWork.names(NbG3P27FetchVERSIONWork.open().fetchPage(1, 1), 'Name'));
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
