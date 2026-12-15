public class Gp {
  public static String mask(String s) {
    if (s == null) return 'null';
    return s.replaceAll('\\b[0-9a-zA-Z]{3}0[0-9a-zA-Z]{11}(?:[0-9a-zA-Z]{3})?\\b', '[ID]');
  }
  public static String ex(Exception e) {
    String s = 'EX ' + e.getTypeName() + ': ' + e.getMessage();
    if (e instanceof DmlException) {
      DmlException d = (DmlException) e;
      s += ' | n=' + d.getNumDml();
      if (d.getNumDml() > 0) { s += ' st=' + String.valueOf(d.getDmlType(0)) + ' f=' + String.valueOf(d.getDmlFieldNames(0)) + ' msg=' + d.getDmlMessage(0); }
    }
    return mask(s);
  }
  static String errs(List<Database.Error> l) { String s = ''; for (Database.Error er : l) { s += ' ' + String.valueOf(er.getStatusCode()) + ':' + er.getMessage() + ':' + String.valueOf(er.getFields()); } return s; }
  public static String sr(List<Database.SaveResult> r) { String s = ''; for (Database.SaveResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static String ur(List<Database.UpsertResult> r) { String s = ''; for (Database.UpsertResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + (x.isCreated() ? ' created' : '') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static String dr(List<Database.DeleteResult> r) { String s = ''; for (Database.DeleteResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static void fin(String s) { System.assert(false, 'RESULT => ' + mask(s)); }
}
