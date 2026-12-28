TimeSheetEntry entry = new TimeSheetEntry();
List<String> answers = new List<String>();
String body = '{"TimeSheetEntries":{"records":[]}}';
for (Type target : new List<Type>{Shift.class, ResourceAbsence.class, TimeSheet.class, WorkOrder.class}) {
    try {
        JSON.deserializeStrict(body, target);
        answers.add('ok');
    } catch (Exception e) {
        answers.add(e.getTypeName() + ' ' + e.getMessage());
    }
    try {
        answers.add(JSON.serialize(JSON.deserialize(body, target)));
    } catch (Exception e) {
        answers.add(e.getTypeName() + ' ' + e.getMessage());
    }
}
System.debug('OBS|' + String.join(answers, ' / '));
