public class FailureNames {
    public static String probe(String op) {
        try {
            try { insert new Contact(); }
            catch (DmlException e) {
                List<String> names = e.getDmlFieldNames(0);
                String s = 'before=' + names.size();
                if (op == 'copy') { names = names.clone(); }
                if (op == 'clear' || op == 'copy') { names.clear(); }
                if (op == 'add') { names.add('X'); }
                if (op == 'remove') { names.remove(0); }
                if (op == 'set') { names[0] = 'X'; }
                if (op == 'tokens') { e.getDmlFields(0).clear(); }
                return s + ' after=' + names.size() + ' read=' + e.getDmlFieldNames(0).size();
            }
        } catch (Exception ex) { return 'caught ' + ex.getTypeName() + ':' + ex.getMessage(); }
        return 'no failure';
    }
}
