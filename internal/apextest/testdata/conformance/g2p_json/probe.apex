Map<String,Object> rows = new Map<String,Object>();
Map<String,String> getters = new Map<String,String>{
    'absent' => '{}', 'number' => '{"computed":99}', 'word' => '{"caption":"blue"}',
    'flag' => '{"enabled":true}', 'seeded' => '{"seed":7,"computed":99}',
    'null' => '{"seed":7,"computed":null}', 'malformed' => '{"seed":7,"computed":{"n":1}}'
};
for (String k : getters.keySet()) {
    for (Boolean strict : new List<Boolean>{false,true}) {
        String label = 'getter_' + k + (strict ? '_strict' : '_lax');
        try {
            GateJsonDto d = (GateJsonDto)(strict ? JSON.deserializeStrict(getters.get(k),GateJsonDto.class)
                : JSON.deserialize(getters.get(k),GateJsonDto.class));
            rows.put(label, new List<Object>{d.computed,d.caption,d.enabled,JSON.deserializeUntyped(JSON.serialize(d))});
        } catch (Exception e) {
            rows.put(label, new List<String>{e.getTypeName(),e.getMessage()});
        }
    }
}
Map<String,String> kinds = new Map<String,String>{
    'Attachments' => 'Attachment','Notes' => 'Note','CombinedAttachments' => 'CombinedAttachment',
    'NotesAndAttachments' => 'NoteAndAttachment','AttachedContentDocuments' => 'AttachedContentDocument',
    'ContentDocumentLinks' => 'ContentDocumentLink','wrong_type' => 'Note','wrong_column' => 'Note'
};
for (String k : kinds.keySet()) {
    String rel = k.startsWith('wrong_') ? 'ContentDocumentLinks' : k;
    String fields = k == 'wrong_column' ? ',"Title":"blue"' :
        (rel == 'ContentDocumentLinks' ? ',"ShareType":"V"' : '');
    String input = '{"attributes":{"type":"GateJson__c"},"' + rel +
        '":{"totalSize":1,"done":true,"records":[{"attributes":{"type":"' + kinds.get(k) + '"}' + fields + '}]}}';
    for (String mode : new List<String>{'lax','strict','generic'}) {
        String label = 'child_' + k + '_' + mode;
        try {
            SObject d = (SObject)(mode == 'strict' ? JSON.deserializeStrict(input,GateJson__c.class)
                : JSON.deserialize(input,mode == 'generic' ? SObject.class : GateJson__c.class));
            List<SObject> children = d.getSObjects(rel);
            SObject child = children[0];
            Map<String,Object> serialized = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(d));
            rows.put(label,new List<Object>{children.size(),String.valueOf(child.getSObjectType()),
                rel == 'ContentDocumentLinks' ? child.get('ShareType') : null,serialized.containsKey(rel)});
        } catch (Exception e) {
            rows.put(label,new List<String>{e.getTypeName(),e.getMessage()});
        }
    }
}
Map<String,String> times = new Map<String,String>{
    'start' => '0000-01-01T00:00:00.000Z','leap' => '0000-02-29T12:34:56.000Z',
    'end30' => '0000-12-30T12:34:56.000Z','end31' => '0000-12-31T12:34:56.000Z',
    'offset' => '0000-12-30T12:34:56.123+02:00','invalid' => '0000-02-30T12:34:56.000Z',
    'ordinary' => '2024-02-29T09:15:42.123Z'
};
for (String k : times.keySet()) {
    String scalar = JSON.serialize(times.get(k));
    for (Boolean strict : new List<Boolean>{false,true}) {
        for (String shape : new List<String>{'root','field','list'}) {
            String label = 'time_' + k + '_' + shape + (strict ? '_strict' : '_lax');
            try {
                Datetime dt;
                String encoded;
                if (shape == 'root') {
                    dt = (Datetime)(strict ? JSON.deserializeStrict(scalar,Datetime.class) : JSON.deserialize(scalar,Datetime.class));
                    encoded = JSON.serialize(dt);
                } else if (shape == 'field') {
                    String input = '{"stamp":' + scalar + '}';
                    GateJsonDto d = (GateJsonDto)(strict ? JSON.deserializeStrict(input,GateJsonDto.class) : JSON.deserialize(input,GateJsonDto.class));
                    dt = d.stamp;
                    Map<String,Object> m = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(d));
                    encoded = JSON.serialize(m.get('stamp'));
                } else {
                    String input = '[' + scalar + ']';
                    List<Datetime> dates = (List<Datetime>)(strict ? JSON.deserializeStrict(input,List<Datetime>.class) : JSON.deserialize(input,List<Datetime>.class));
                    dt = dates[0];
                    List<Object> a = (List<Object>)JSON.deserializeUntyped(JSON.serialize(dates));
                    encoded = JSON.serialize(a[0]);
                }
                rows.put(label,new List<Object>{dt.getTime(),encoded});
            } catch (Exception e) {
                rows.put(label,new List<String>{e.getTypeName()});
            }
        }
    }
}
