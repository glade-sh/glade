public class Pb_token {

    public static String run() {
        List<String> out = new List<String>();

        try { Schema.Address a = new Schema.Address(); a.put(Schema.Address.Street, 'tok'); a.put(Schema.Address.City, 'tc'); out.add('tokenPut=' + a.Street + ',' + a.City); } catch (Exception e) { out.add('tokenPut=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { SObject a = Schema.getGlobalDescribe().get('Address').newSObject(); Schema.SObjectField f = Schema.Address.Street; a.put(f, 'tok2'); out.add('dynTokenPut=' + a.get(f)); } catch (Exception e) { out.add('dynTokenPut=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); Schema.SObjectField f = Schema.Address.Latitude; a.put(f, 'abc'); out.add('tokenBadType=ok'); } catch (Exception e) { out.add('tokenBadType=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
