@IsTest
public without sharing class L2Trace {
    public static Integer STOP = 0;
    public static String STOPAT = '';
    public static List<String> TRACE = new List<String>();
    public static void tick(String label, Object detail) {
        TRACE.add(label + ' ' + detail);
        if (TRACE.size() == STOP || label == STOPAT) System.assert(false, 'TRACE|' + String.join(TRACE, '\n'));
    }
    public static String pop(SObject row) {
        Map<String, Object> m = row.getPopulatedFieldsAsMap();
        List<String> out = new List<String>();
        for (String k : m.keySet()) { Object v = m.get(k); out.add(k + '=' + (v instanceof Datetime || v instanceof Date ? 'D' : String.valueOf(v))); }
        out.sort();
        return String.join(out, ',');
    }
    private Integer serial = 0;
    private Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
    private List<String> parentFailures = new List<String>();
    private Set<String> seenFailures = new Set<String>();
    private String parentType;
    private String parentMode;
    private String needsValue;
    private String step;

    public static void probe(String objectName, String fieldName) {
        new L2Trace().observe(objectName, fieldName);
    }

    public static List<String> CAPTURED = new List<String>();

    private static void fact(String channel, Object body) {
        CAPTURED.add(channel + '|' + JSON.serialize(body));
        System.debug(LoggingLevel.ERROR, channel + '|' + JSON.serialize(body));
    }

    private void observe(String objectName, String fieldName) {
        Schema.SObjectType objectType = objects.get(objectName.toLowerCase());
        Schema.SObjectField token = objectType == null ? null :
            objectType.getDescribe().fields.getMap().get(fieldName);
        if (token == null) {
            fact('DESCRIBE', new Map<String, Object>{
                'state' => 'absent', 'missing' => objectType == null ? 'object' : 'field'
            });
            fact('SETUP', 'notAttempted');
            fact('ORDER', 'unavailable');
            return;
        }

        Schema.DescribeFieldResult field = token.getDescribe();
        List<Schema.SObjectType> targetTypes = field.getReferenceTo();
        List<String> names = new List<String>();
        for (Schema.SObjectType target : targetTypes) names.add(String.valueOf(target));

        fact('DESCRIBE', new Map<String, Object>{
            'state' => 'present', 'type' => String.valueOf(field.getType()),
            'objectCreateable' => objectType.getDescribe().isCreateable(),
            'objectUpdateable' => objectType.getDescribe().isUpdateable(),
            'objectDeletable' => objectType.getDescribe().isDeletable(),
            'createable' => field.isCreateable(), 'nillable' => field.isNillable(),
            'defaultedOnCreate' => field.isDefaultedOnCreate(),
            'groupable' => field.isGroupable(), 'sortable' => field.isSortable(),
            'filterable' => field.isFilterable(), 'cascadeDelete' => field.isCascadeDelete(),
            'restrictedDelete' => field.isRestrictedDelete(), 'namePointing' => field.isNamePointing(),
            'idLookup' => field.isIdLookup(), 'custom' => field.isCustom(),
            'relationshipName' => field.getRelationshipName(), 'relationshipOrder' => field.getRelationshipOrder()
        });
        // Some polymorphic lookups have hundreds of targets. Keep each transport record bounded.
        fact('DESCRIBE-REFS', names.size());
        for (Integer i = 0; i < names.size(); i += 20) {
            List<String> chunk = new List<String>();
            for (Integer j = i; j < names.size() && j < i + 20; j++) chunk.add(names[j]);
            fact('DESCRIBE-REFS', chunk);
        }

        Map<String, Object> setup = new Map<String, Object>();
        Object order = 'unavailable';
        try {
            order = prepareAndOrder(objectName, objectType, fieldName, field, targetTypes, setup);
        } catch (Exception error) {
            // Put query errors after successful setup on the order channel.
            if (setup.get('state') == 'ready') {
                order = new Map<String, Object>{'state' => 'queryFailed', 'type' => error.getTypeName()};
            } else {
                setup.put('state', 'setup-unavailable');
                setup.put('step', step);
                setup.put('type', error.getTypeName());
                setup.put('status', statusCode(error));
            }
        }
        tick('end', setup);
        for (String failure : parentFailures) { CAPTURED.add('SETUP-PARENT|' + failure); System.debug(LoggingLevel.ERROR, 'SETUP-PARENT|' + failure); }
        fact('SETUP', setup);
        fact('ORDER', order);
    }

    private Object prepareAndOrder(String objectName, Schema.SObjectType objectType,
                                   String fieldName, Schema.DescribeFieldResult field,
                                   List<Schema.SObjectType> targets, Map<String, Object> setup) {
        step = 'childEligibility';
        if (!objectType.getDescribe().isCreateable()) {
            setup.put('state', 'setup-unavailable');
            setup.put('reason', 'notCreateable');
            return 'unavailable';
        }
        if (!field.isSortable() || field.getType() != Schema.DisplayType.REFERENCE) {
            setup.put('state', 'setup-unavailable');
            setup.put('reason', 'notSortableReference');
            return 'unavailable';
        }

        Boolean derivedWorkOrder = objectName == 'WorkPlan' && fieldName == 'WorkOrderId';
        // The WorkPlan fixture observes the derived WorkOrderId via ParentRecordId.
        String writeField = derivedWorkOrder ? 'ParentRecordId' : fieldName;
        if (!derivedWorkOrder && !field.isCreateable()) {
            setup.put('state', 'setup-unavailable');
            setup.put('reason', 'fieldNotCreateable');
            return 'unavailable';
        }
        step = 'parents';
        if (objectName == 'User' && fieldName == 'DelegatedApproverId') {
            targets = new List<Schema.SObjectType>{User.SObjectType};
        }
        List<Id> ids = parents(targets, 2, 1);
        if (ids.isEmpty()) {
            setup.put('state', 'setup-unavailable');
            setup.put('reason', 'parentFail');
            return 'unavailable';
        }
        setup.put('parentType', parentType);
        setup.put('parentMode', parentMode);
        if (parentMode == 'created') reverseNames(ids, setup);

        step = 'childBuild';
        List<SObject> children = new List<SObject>();
        for (Integer index = 0; index < 3; index++) {
            needsValue = null;
            SObject child = build(objectType, 1, writeField);
            if (needsValue != null) {
                setup.put('state', 'setup-unavailable');
                setup.put('reason', 'needsValue');
                setup.put('input', needsValue);
                return 'unavailable';
            }
            Id value = index == 0 ? null : ids[index - 1];
            if (index == 0 && derivedWorkOrder) {
                List<Id> sessions = support('MessagingSession', 1, 1);
                if (sessions.isEmpty()) {
                    setup.put('state', 'setup-unavailable');
                    setup.put('reason', 'parentFail');
                    return 'unavailable';
                }
                value = sessions[0];
            }
            if (index == 0 && objectName == 'CampaignMember') {
                Boolean byContact = fieldName == 'ContactId';
                List<Id> alternative = support(byContact ? 'Lead' : 'Contact', 1, 1);
                if (!alternative.isEmpty()) child.put(byContact ? 'LeadId' : 'ContactId', alternative[0]);
            }
            if (index > 0 && objectName == 'AccountPartner' && fieldName == 'OpportunityId') {
                child.put('AccountFromId', null);
            }
            child.put(writeField, value);
            children.add(child);
        }
        step = 'childInsert'; tick('childInsert', '');
        insertRows(children);

        // A default, automation or a derived lookup may replace the intended fixture values.
        step = 'verifyFixture'; tick('verifyFixture', '');
        Map<Id, String> labels = new Map<Id, String>{
            children[0].Id => 'N', children[1].Id => 'L', children[2].Id => 'H'
        };
        Set<Id> childIds = labels.keySet();
        String query = 'SELECT Id,' + fieldName + ' FROM ' + objectName + ' WHERE Id IN :childIds';
        List<SObject> persisted = Database.query(query);
        Boolean verified = persisted.size() == 3;
        for (SObject child : persisted) {
            String label = labels.get(child.Id);
            Object expected = label == 'N' ? null : (label == 'L' ? ids[0] : ids[1]);
            if (child.get(fieldName) != expected) verified = false;
        }
        if (!verified) {
            setup.put('state', 'setup-unavailable');
            setup.put('reason', 'fixtureValuesChanged');
            return 'unavailable';
        }
        tick('ready', '');
        setup.put('state', 'ready');

        Map<String, String> vectors = new Map<String, String>();
        for (String clause : new List<String>{
            'NULLS FIRST', 'NULLS LAST', 'ASC', 'DESC', 'DESC NULLS LAST', 'DESC NULLS FIRST'
        }) {
            String vector = '';
            for (SObject child : Database.query(query + ' ORDER BY ' + fieldName + ' ' + clause)) {
                vector += labels.get(child.Id);
            }
            vectors.put(clause, vector);
        }
        return vectors;
    }

    private void reverseNames(List<Id> ids, Map<String, Object> setup) {
        try {
            Schema.SObjectType token = objects.get(parentType.toLowerCase());
            Schema.SObjectField name = token.getDescribe().fields.getMap().get('Name');
            if (name == null || !name.getDescribe().isUpdateable() ||
                name.getDescribe().getType() != Schema.DisplayType.STRING) return;
            SObject low = token.newSObject(ids[0]);
            SObject high = token.newSObject(ids[1]);
            low.put('Name', 'zz null probe');
            high.put('Name', 'aa null probe');
            update new List<SObject>{low, high};
            setup.put('parentNames', 'reversed');
        } catch (Exception error) {
            setup.put('parentNames', statusCode(error));
        }
    }

    private static String statusCode(Exception error) {
        if (error instanceof DmlException) {
            DmlException dml = (DmlException)error;
            if (dml.getNumDml() > 0) return String.valueOf(dml.getDmlType(0));
        }
        return error.getTypeName();
    }

    private void parentFailure(String type, String phase, String reason, String exceptionType) {
        String encoded = JSON.serialize(new Map<String, Object>{
            'type' => type, 'phase' => phase, 'reason' => reason, 'exception' => exceptionType
        });
        if (seenFailures.add(encoded)) { parentFailures.add(encoded); TRACE.add('fail ' + encoded); }
    }

    private List<Id> support(String type, Integer count, Integer depth) {
        Schema.SObjectType token = objects.get(type.toLowerCase());
        if (token != null) return parents(new List<Schema.SObjectType>{token}, count, depth);
        parentFailure(type, 'describe', 'absent', null);
        return new List<Id>();
    }

    private List<Id> parents(List<Schema.SObjectType> targets, Integer count, Integer depth) {
        List<Schema.SObjectType> candidates = new List<Schema.SObjectType>();
        for (Schema.SObjectType target : targets) if (String.valueOf(target) == 'Account') candidates.add(target);
        for (Schema.SObjectType target : targets) if (String.valueOf(target) != 'Account') candidates.add(target);
        for (Schema.SObjectType target : candidates) {
            String type = String.valueOf(target);
            if (Limits.getQueries() >= 75 || Limits.getDmlStatements() >= 110) {
                parentFailure(type, 'fixture', 'fixtureBudget', null);
                break;
            }
            if (type == 'User' && count == 1) {
                parentType = type;
                parentMode = 'existing';
                return new List<Id>{UserInfo.getUserId()};
            }
            Schema.DescribeSObjectResult describe = target.getDescribe();
            if (!describe.isCreateable()) {
                parentFailure(type, 'insert', 'notCreateable', null);
            } else if (depth > 2) {
                parentFailure(type, 'insert', 'fixtureDepth', null);
            } else {
                List<Id> created = createParents(target, type, count, depth);
                if (!created.isEmpty()) return created;
            }
            if (!describe.isQueryable()) {
                parentFailure(type, 'query', 'notQueryable', null);
                continue;
            }
            try {
                tick('query', type);
                List<Id> found = new List<Id>();
                for (SObject row : Database.query('SELECT Id FROM ' + type + ' ORDER BY Id LIMIT ' + count)) {
                    found.add(row.Id);
                }
                if (found.size() == count) {
                    parentType = type;
                    parentMode = 'existing';
                    return found;
                }
                parentFailure(type, 'query', 'tooFewVisible', null);
            } catch (Exception error) {
                parentFailure(type, 'query', statusCode(error), error.getTypeName());
            }
        }
        return new List<Id>();
    }

    private List<Id> createParents(Schema.SObjectType target, String type, Integer count, Integer depth) {
        List<Id> result = new List<Id>();
        String callerNeedsValue = needsValue;
        try {
            List<SObject> rows = new List<SObject>();
            for (Integer i = 0; i < count; i++) {
                needsValue = null;
                rows.add(build(target, depth, null));
                if (needsValue != null) {
                    parentFailure(type, 'build', 'needsValue:' + needsValue, null);
                    return result;
                }
            }
            insertRows(rows);
            List<String> ordered = new List<String>();
            for (SObject row : rows) ordered.add(String.valueOf(row.Id));
            ordered.sort();
            for (String value : ordered) result.add((Id)value);
            parentType = type;
            parentMode = 'created';
        } catch (Exception error) {
            parentFailure(type, 'create', statusCode(error), error.getTypeName());
        } finally {
            needsValue = callerNeedsValue;
        }
        return result;
    }

    private static void insertRows(List<SObject> rows) {
        for (SObject r : rows) TRACE.add('row ' + r.getSObjectType() + ' ' + pop(r));
        tick('insert', rows[0].getSObjectType());
        if (rows[0].getSObjectType() == User.SObjectType) {
            System.runAs(new User(Id = UserInfo.getUserId())) { insert rows; }
        } else {
            insert rows;
        }
    }

    private SObject build(Schema.SObjectType target, Integer depth, String skipField) {
        SObject row = target.newSObject(null, true);
        String type = String.valueOf(target);
        Map<String, Schema.SObjectField> fields = target.getDescribe().fields.getMap();
        explicitValues(row, type, fields, skipField, depth);
        List<String> names = new List<String>(fields.keySet());
        names.sort();
        for (String name : names) {
            Schema.DescribeFieldResult field = fields.get(name).getDescribe();
            name = field.getName();
            if (name == skipField || !field.isCreateable() || field.isNillable() ||
                field.isDefaultedOnCreate() || row.get(name) != null) continue;
            Schema.DisplayType kind = field.getType();
            if (kind == Schema.DisplayType.PICKLIST || kind == Schema.DisplayType.MULTIPICKLIST) {
                needsValue = type + '.' + name;
                break;
            }
            if (kind == Schema.DisplayType.REFERENCE) {
                List<Id> references = parents(field.getReferenceTo(), 1, depth + 1);
                if (!references.isEmpty()) row.put(name, references[0]);
            } else {
                Object value = filler(field, kind);
                if (value != null) row.put(name, value);
            }
        }
        return row;
    }

    private Object filler(Schema.DescribeFieldResult field, Schema.DisplayType kind) {
        serial++;
        if (kind == Schema.DisplayType.STRING || kind == Schema.DisplayType.TEXTAREA ||
            kind == Schema.DisplayType.ENCRYPTEDSTRING) {
            String value = 'NP' + serial;
            Integer length = field.getLength();
            return length > 0 && value.length() > length ? value.left(length) : value;
        }
        if (kind == Schema.DisplayType.EMAIL) return 'np' + serial + '@example.invalid';
        if (kind == Schema.DisplayType.PHONE) return '555' + serial;
        if (kind == Schema.DisplayType.URL) return 'https://example.invalid/' + serial;
        if (kind == Schema.DisplayType.BOOLEAN) return false;
        if (kind == Schema.DisplayType.DATE) return Date.today();
        if (kind == Schema.DisplayType.DATETIME) return System.now();
        if (kind == Schema.DisplayType.TIME) return Time.newInstance(1, 0, 0, 0);
        if (kind == Schema.DisplayType.INTEGER) return 1;
        if (kind == Schema.DisplayType.DOUBLE || kind == Schema.DisplayType.CURRENCY ||
            kind == Schema.DisplayType.PERCENT) return 1;
        return null;
    }

    private void explicitValues(SObject row, String type, Map<String, Schema.SObjectField> fields,
                                String skipField, Integer depth) {
        // These literals and supporting dependencies come from the selected hand/retry fixtures.
        Map<String, Object> values = new Map<String, Object>();
        if (type == 'Order') {
            values.put('EffectiveDate', Date.today());
            values.put('Status', 'Draft');
        } else if (type == 'Opportunity') {
            values.put('Name', 'Synthetic Opportunity');
            values.put('StageName', 'Prospecting');
            values.put('CloseDate', Date.today());
        } else if (type == 'Event') {
            values.put('DurationInMinutes', 30);
            values.put('ActivityDateTime', System.now());
        } else if (type == 'Shift' || type == 'TimeSlot') {
            Schema.SObjectField start = fields.get('StartTime');
            if (start != null && start.getDescribe().getType() == Schema.DisplayType.DATETIME) {
                Datetime now = System.now();
                values.put('StartTime', now);
                values.put('EndTime', now.addHours(1));
            } else if (start != null && start.getDescribe().getType() == Schema.DisplayType.TIME) {
                values.put('StartTime', Time.newInstance(1, 0, 0, 0));
                values.put('EndTime', Time.newInstance(2, 0, 0, 0));
            }
        } else if (type == 'User') {
            serial++;
            values.put('Username', 'np' + serial + '.' + UserInfo.getOrganizationId() + '.' +
                System.now().getTime() + '@example.invalid');
            values.put('Alias', 'np' + serial);
            values.put('LastName', 'Null Probe');
            values.put('Email', 'np' + serial + '@example.invalid');
            values.put('EmailEncodingKey', 'UTF-8');
            values.put('LanguageLocaleKey', 'en_US');
            values.put('LocaleSidKey', 'en_US');
            values.put('TimeZoneSidKey', 'GMT');
            values.put('ProfileId', UserInfo.getProfileId());
        }
        for (String name : values.keySet()) {
            if (name != skipField && fields.containsKey(name)) row.put(name, values.get(name));
        }
        String supportField;
        String supportType;
        if (type == 'Asset') {
            supportField = skipField == 'AccountId' ? 'ContactId' : 'AccountId';
            supportType = skipField == 'AccountId' ? 'Contact' : 'Account';
        } else if (type == 'Contact' || type == 'Order' || type == 'Contract') {
            supportField = 'AccountId';
            supportType = 'Account';
        } else if (type == 'AssetWarranty') {
            supportField = 'AssetId';
            supportType = 'Asset';
        }
        if (supportField != null && supportField != skipField && fields.containsKey(supportField)) {
            List<Id> rows = support(supportType, 1, depth + 1);
            if (!rows.isEmpty()) row.put(supportField, rows[0]);
        }
    }
}
