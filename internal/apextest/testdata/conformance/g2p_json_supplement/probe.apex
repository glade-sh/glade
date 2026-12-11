Map<String, Object> rows = new Map<String, Object>();
Map<String, String> inputs = new Map<String, String>{
    'absent' => '{"seed":7}',
    'valid_computed' => '{"seed":7,"computed":99}',
    'invalid_computed' => '{"seed":7,"computed":{"nested":99}}',
    'null_computed' => '{"seed":7,"computed":null}',
    'folded_computed' => '{"seed":7,"COMPUTED":99}',
    'fallback' => '{"fallback":99}',
    'auto_read' => '{"autoRead":9}',
    'private_write' => '{"privateWrite":10}',
    'writable' => '{"writable":"opal"}'
};
for (String key : inputs.keySet()) {
    for (Boolean strict : new List<Boolean>{false, true}) {
        String name = key + (strict ? '_strict' : '_lax');
        try {
            GateJsonSupplementDto decoded = (GateJsonSupplementDto)(strict
                ? JSON.deserializeStrict(inputs.get(key), GateJsonSupplementDto.class)
                : JSON.deserialize(inputs.get(key), GateJsonSupplementDto.class));
            rows.put(name, new List<Object>{decoded.seed, decoded.computed, decoded.autoRead, decoded.fallback,
                decoded.privateWrite, decoded.writable, decoded.readComputed(), JSON.deserializeUntyped(JSON.serialize(decoded))});
        } catch (Exception e) {
            rows.put(name, new List<String>{e.getTypeName(), e.getMessage()});
        }
    }
}

String empty = '{"attributes":{"type":"GateJson__c"},"ContentDocumentLinks":{"totalSize":0,"done":true,"records":[]}}';
String populated = empty.replace('"totalSize":0','"totalSize":1').replace('"records":[]',
    '"records":[{"attributes":{"type":"ContentDocumentLink"},"ShareType":"V","Visibility":"AllUsers"}]');
Map<String,String> envelopes = new Map<String,String>{
    'empty_links' => empty,
    'lower_links' => empty.replace('ContentDocumentLinks','contentdocumentlinks'),
    'populated_links' => populated,
    'lower_populated_links' => populated.replace('ContentDocumentLinks','contentdocumentlinks'),
    'lower_columns' => populated.replace('ShareType','sharetype').replace('Visibility','visibility'),
    'unknown_empty' => empty.replace('ContentDocumentLinks','MissingRelationship'),
    'naked_links' => '{"attributes":{"type":"GateJson__c"},"ContentDocumentLinks":[]}',
    'invalid_links' => populated.replace('"ShareType":"V"','"Title":"blue"')
};
for(String key : envelopes.keySet()) {
    String relationship = key == 'unknown_empty' ? 'MissingRelationship' : 'ContentDocumentLinks';
    String input = envelopes.get(key);
    for(String mode : new List<String>{'lax','strict','generic'}) {
        String slot = key + '_' + mode;
        try {
            SObject d = (SObject)(mode == 'strict' ? JSON.deserializeStrict(input,GateJson__c.class)
                : JSON.deserialize(input,mode == 'generic' ? SObject.class : GateJson__c.class));
            Map<String,Object> serialized = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(d));
            Boolean hasKey = serialized.containsKey(relationship);
            try {
                List<SObject> children = d.getSObjects(relationship);
                SObject child = children == null || children.isEmpty() ? null : children[0];
                rows.put(slot,new List<Object>{hasKey,children == null ? null : children.size(),
                    child == null ? null : String.valueOf(child.getSObjectType()),
                    child == null ? null : child.get('ShareType'),child == null ? null : child.get('Visibility')});
            } catch(Exception e) {
                rows.put(slot,new List<Object>{hasKey,'access',e.getTypeName(),e.getMessage()});
            }
        } catch(Exception e) {
            rows.put(slot,new List<String>{'deserialize',e.getTypeName(),e.getMessage()});
        }
    }
}
