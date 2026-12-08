public class Pb_typed {

    public static String run() {
        List<String> out = new List<String>();

        Schema.Location loc = new Schema.Location(Name = 'G2P typed'); insert loc;
        Schema.SObjectType at = Schema.getGlobalDescribe().get('Address');
        try { SObject a = at.newSObject(); a.put('ParentId', loc.Id); a.put('Street', 's1'); a.put('City', 'c1'); insert a; out.add('dynNew=' + a.get('Street') + ',' + a.get('City') + ',' + (a.Id != null)); } catch (Exception e) { out.add('dynNew=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(ParentId = loc.Id, Street = 's2'); a.put('City', 'c2'); a.put('State', 'st2'); insert a; out.add('typedPutString=' + a.Street + ',' + a.City + ',' + a.State); } catch (Exception e) { out.add('typedPutString=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = [SELECT Id, Street FROM Address WHERE Street = 's2' LIMIT 1]; q.put('Street', 'q2'); q.put('City', 'qc'); update q; Schema.Address r = [SELECT Street, City FROM Address WHERE Id = :q.Id]; out.add('queriedPut=' + r.Street + ',' + r.City); } catch (Exception e) { out.add('queriedPut=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = [SELECT Id, Street FROM Address WHERE Street = 'q2' LIMIT 1]; out.add('queriedUnqueriedRead=' + q.get('City')); } catch (Exception e) { out.add('queriedUnqueriedRead=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address j = (Schema.Address) JSON.deserialize('{"attributes":{"type":"Address"},"Street":"js","City":"jc"}', Schema.Address.class); j.put('Street', 'jz'); j.put('PostalCode', '12345'); out.add('jsonPut=' + j.Street + ',' + j.City + ',' + j.PostalCode); } catch (Exception e) { out.add('jsonPut=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { SObject j = (SObject) JSON.deserialize('{"attributes":{"type":"Address"},"Street":"js2"}', Schema.Address.class); j.put('City', 'jc2'); out.add('jsonSObjectPut=' + j.get('Street') + ',' + j.get('City')); } catch (Exception e) { out.add('jsonSObjectPut=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); a.put('Latitude', 'abc'); out.add('putBadType=ok'); } catch (Exception e) { out.add('putBadType=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); a.put('Latitude', 12.5); a.put('Longitude', 13.5); out.add('putDecimal=' + a.get('Latitude') + ',' + a.get('Longitude')); } catch (Exception e) { out.add('putDecimal=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); a.put('NoSuchField__c', 'x'); out.add('putUnknown=ok'); } catch (Exception e) { out.add('putUnknown=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); out.add('getUnknown=' + a.get('NoSuchField__c')); } catch (Exception e) { out.add('getUnknown=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); a.put('Id', 'x'); out.add('putId=ok'); } catch (Exception e) { out.add('putId=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); a.put('street', 'lower'); out.add('putLowerCase=' + a.Street); } catch (Exception e) { out.add('putLowerCase=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address a = new Schema.Address(); a.put('Street', null); out.add('putNull=' + a.Street + ',' + a.isSet('Street')); } catch (Exception e) { out.add('putNull=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
