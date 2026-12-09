public without sharing class NbG3P27NextIndexVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P27NextIndexVERSIONWork.seed();
            result = 'nextIndex=' + NbG3P27NextIndexVERSIONWork.page().getNextIndex();
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
