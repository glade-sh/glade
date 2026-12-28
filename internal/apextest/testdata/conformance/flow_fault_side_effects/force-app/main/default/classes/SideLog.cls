public without sharing class SideLog {
    public class BoomException extends Exception {}
    public static String events = '';
    public static Boolean armed = true;
    public static String scrub(String text) {
        if (text == null) return 'null';
        text = text.replaceAll('[a-zA-Z0-9]{15}([a-zA-Z0-9]{3})?(?![a-zA-Z0-9])', '#').replaceAll('\\s+', ' ');
        return text.length() > 260 ? text.substring(0, 260) : text;
    }
    public static String failure(Exception e) {
        if (e instanceof DmlException) {
            return e.getTypeName() + ' ' + e.getDmlStatusCode(0) + ' ' + scrub(e.getDmlMessage(0));
        }
        return e.getTypeName() + ' ' + scrub(e.getMessage());
    }
    public static String results(List<Database.SaveResult> saved) {
        List<String> out = new List<String>();
        for (Database.SaveResult r : saved) {
            out.add(r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + ' ' + scrub(r.getErrors()[0].getMessage()));
        }
        return String.join(out, ' | ');
    }
}
