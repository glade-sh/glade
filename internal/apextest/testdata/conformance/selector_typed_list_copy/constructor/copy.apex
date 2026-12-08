List<Contact> contacts = null;
List<String> labels = null;
List<List<Contact>> groups = null;
List<String> observations = new List<String>();
observations.add('contacts=' + new List<Contact>(contacts).size());
observations.add('labels=' + new List<String>(labels).size());
observations.add('groups=' + new List<List<Contact>>(groups).size());
observations.add('literal=' + new List<List<Contact>>{contacts}.size());
Integer visits = 0;
try {
    for (Contact record : contacts) {
        visits++;
    }
    observations.add('foreach=' + visits);
} catch (Exception e) {
    observations.add('foreach=' + visits + ',' + e.getTypeName() + ',' + e.getMessage());
}
System.assert(false, 'OBS|' + String.join(observations, '|'));
