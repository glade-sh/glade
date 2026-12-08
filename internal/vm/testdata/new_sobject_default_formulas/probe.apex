// Capture only DEFAULT_MATRIX lines. All caller and organization comparisons stay in Apex.
List<String> names = new List<String>{
    'Instant__c', 'TomorrowInstant__c', 'NextHalfHour__c', 'NextWeek__c',
    'FixedDate__c', 'MonthEnd__c', 'FixedTime__c', 'Joined__c',
    'FromNumber__c', 'Uppercase__c', 'Choice__c', 'Arithmetic__c',
    'Rounded__c', 'Remainder__c', 'Enabled__c', 'Disabled__c',
    'Logical__c', 'CurrentUser__c', 'CurrentProfile__c', 'CurrentOrgName__c',
    'CurrentOrgId__c', 'Stage__c'
};
Map<String,Schema.SObjectField> metadata = DefaultMatrix__c.SObjectType.getDescribe().fields.getMap();
List<String> available = new List<String>();
for (String name : names) {
    if (metadata.containsKey(name.toLowerCase())) {
        available.add(name);
    } else {
        System.debug(LoggingLevel.ERROR,'DEFAULT_MATRIX|' + JSON.serialize(new Map<String,Object>{
            'field'=>name, 'deployed'=>false
        }));
    }
}
Id profileId = UserInfo.getProfileId();
String profileName = [SELECT Name FROM Profile WHERE Id = :profileId].Name;
Organization organization = [SELECT Id, Name FROM Organization LIMIT 1];
Schema.RecordTypeInfo rt = DefaultMatrix__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('Probe');
System.assert(rt != null && rt.isAvailable() && rt.getRecordTypeId() != null,
    'The Probe record type must be assigned to the capture user.');
Savepoint start = Database.setSavepoint();
try {
    for (String route : new List<String>{'loadNull','loadExplicit','plain','insertOmitted'}) {
        DefaultMatrix__c row;
        Date beforeDate = Date.today();
        Datetime lowerClock = System.now();
        try {
            if (route == 'loadNull') {
                row = (DefaultMatrix__c)DefaultMatrix__c.SObjectType.newSObject(null,true);
            } else if (route == 'loadExplicit') {
                row = (DefaultMatrix__c)DefaultMatrix__c.SObjectType.newSObject(rt.getRecordTypeId(),true);
            } else if (route == 'plain') {
                row = new DefaultMatrix__c();
            } else {
                row = new DefaultMatrix__c(Name='probe');
                insert row;
                Id insertedId = row.Id;
                List<String> selectFields = new List<String>{'Id','RecordTypeId'};
                selectFields.addAll(available);
                row = (DefaultMatrix__c)Database.query('SELECT '+String.join(selectFields,',')+
                    ' FROM DefaultMatrix__c WHERE Id = :insertedId');
            }
        } catch (Exception ex) {
            Map<String,Object> failure = new Map<String,Object>{'route'=>route, 'exception'=>ex.getTypeName()};
            if (ex instanceof DmlException) {
                DmlException de = (DmlException)ex;
                if (de.getNumDml() > 0) failure.put('status',de.getDmlStatusCode(0));
            }
            System.debug(LoggingLevel.ERROR,'DEFAULT_MATRIX|'+JSON.serialize(failure));
            continue;
        }
        Datetime upperClock = System.now();
        Date afterDate = Date.today();
        Map<String,Object> populated = row.getPopulatedFieldsAsMap();
        for (String name : available) {
            Object value = row.get(name);
            // Test narrow types first: Apex also accepts a Date as a Datetime
            // and an Integer or Long as a Decimal.
            String kind = value == null ? 'null' : value instanceof Date ? 'Date' :
                value instanceof Datetime ? 'Datetime' : value instanceof Time ? 'Time' :
                value instanceof Boolean ? 'Boolean' : value instanceof Integer ? 'Integer' :
                value instanceof Long ? 'Long' : value instanceof Decimal ? 'Decimal' :
                value instanceof Double ? 'Double' : value instanceof String ? 'String' : 'other';
            Map<String,Object> obs = new Map<String,Object>{
                'route'=>route, 'field'=>name, 'schemaType'=>String.valueOf(metadata.get(name.toLowerCase()).getDescribe().getType()),
                'apexType'=>kind, 'populated'=>populated.containsKey(name)
            };
            if (name == 'Stage__c') obs.put('usesProbeRecordType',row.RecordTypeId == rt.getRecordTypeId());
            if (name == 'Enabled__c') obs.put('dot',row.Enabled__c);
            if (name.startsWith('Current')) {
                String reference = name == 'CurrentUser__c' ? String.valueOf(UserInfo.getUserId()) :
                    name == 'CurrentProfile__c' ? profileName :
                    name == 'CurrentOrgName__c' ? organization.Name : String.valueOf(organization.Id);
                String actual = value == null ? null : String.valueOf(value);
                String formula = name == 'CurrentUser__c' ? '$User.Id' : name == 'CurrentProfile__c' ? '$Profile.Name' :
                    name == 'CurrentOrgName__c' ? '$Organization.Name' : '$Organization.Id';
                obs.put('literalReference',formula.equals(actual));
                obs.put('referenceNull',reference == null);
                obs.put('matches',reference == null ? actual == null : reference.equals(actual));
                if ((name == 'CurrentUser__c' || name == 'CurrentOrgId__c') && actual != null) {
                    obs.put('matches15',reference.substring(0,15).equals(actual));
                }
            } else if (value != null && kind == 'Datetime') {
                Long t = ((Datetime)value).getTime();
                // Native observations use a three-second tolerance around the clock read.
                Datetime lo = lowerClock.addSeconds(-3);
                Datetime hi = upperClock.addSeconds(3);
                Boolean inRange = false;
                if (name == 'NextHalfHour__c') {
                    // The minute formula retains seconds. Split the input interval at
                    // each minute boundary so that both possible offsets are checked.
                    Datetime cursor = lo;
                    while (cursor <= hi) {
                        Datetime nextMinute = Datetime.newInstanceGMT(cursor.dateGMT(),
                            Time.newInstance(cursor.hourGMT(),cursor.minuteGMT(),0,0)).addMinutes(1);
                        Long endMs = nextMinute <= hi ? nextMinute.getTime()-1 : hi.getTime();
                        Long shift = (30 - Math.mod(cursor.minuteGMT(),30))*60000L;
                        if (cursor.getTime()+shift <= t && t <= endMs+shift) inRange = true;
                        cursor = nextMinute;
                    }
                } else {
                    Long shift = name == 'TomorrowInstant__c' ? 86400000L : 0L;
                    inRange = lo.getTime()+shift <= t && t <= hi.getTime()+shift;
                }
                obs.put('inRange',inRange);
            } else if (name == 'NextWeek__c' && kind == 'Date') {
                Date actual = (Date)value;
                obs.put('inRange',beforeDate.addDays(7) <= actual && actual <= afterDate.addDays(7));
            } else {
                obs.put('value',value);
            }
            System.debug(LoggingLevel.ERROR,'DEFAULT_MATRIX|'+JSON.serialize(obs));
        }
    }
} finally {
    Database.rollback(start);
}
