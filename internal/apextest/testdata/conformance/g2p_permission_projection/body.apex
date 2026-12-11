Id pid = UserInfo.getProfileId();
List<String> outcomes = new List<String>();
for (String item : new List<String>{/* G2_CASES */}) {
    List<String> parts = item.split('~');
    String mode = parts[0], field = parts[1], query = parts[2];
    try {
        List<SObject> found = /* G2_QUERY */;
        if (field == 'size') {
            outcomes.add(String.valueOf(found.size()));
        } else if (found.isEmpty()) {
            outcomes.add('no-row');
        } else if (field == 'present') {
            outcomes.add(String.valueOf(found[0].get('Id') != null));
        } else {
            outcomes.add(String.valueOf(found[0].get(field)));
        }
    } catch (QueryException ex) {
        outcomes.add('QueryException');
    } catch (SObjectException ex) {
        outcomes.add('SObjectException');
    } catch (Exception ex) {
        outcomes.add(ex.getTypeName());
    }
}
/* G2_REPORT */
