public class Pb_methods {

    public static String run() {
        List<String> out = new List<String>();

        Schema.Location loc = new Schema.Location(Name = 'G2P methods'); insert loc;
        Schema.Address a = new Schema.Address(ParentId = loc.Id, Street = 'm1', City = 'mc');
        try { out.add('sobjectType=' + a.getSObjectType()); } catch (Exception e) { out.add('sobjectType=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('populated=' + new List<String>(new Map<String, Object>(a.getPopulatedFieldsAsMap()).keySet()).size()); } catch (Exception e) { out.add('populated=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('isSet=' + a.isSet('Street') + ',' + a.isSet('State')); } catch (Exception e) { out.add('isSet=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { insert a; out.add('inserted=' + (a.Id != null)); } catch (Exception e) { out.add('inserted=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = [SELECT Id, ParentId, Parent.Name FROM Address WHERE Id = :a.Id]; SObject p = q.getSObject('Parent'); out.add('getParent=' + (p == null ? 'null' : String.valueOf(p.get('Name')))); } catch (Exception e) { out.add('getParent=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = [SELECT Id, ParentId FROM Address WHERE Id = :a.Id]; SObject p = q.getSObject('Parent'); out.add('getParentUnqueried=' + (p == null ? 'null' : 'obj')); } catch (Exception e) { out.add('getParentUnqueried=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = [SELECT Id FROM Address WHERE Id = :a.Id]; out.add('getSObjects=' + q.getSObjects('Parent')); } catch (Exception e) { out.add('getSObjects=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address c = a.clone(true, true, false, false); out.add('clone=' + c.Street + ',' + (c.Id == a.Id) + ',' + c.getCloneSourceId()); } catch (Exception e) { out.add('clone=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address c = a.clone(false, true, false, false); out.add('cloneNoId=' + c.Street + ',' + (c.Id == null) + ',' + (c.getCloneSourceId() == a.Id)); } catch (Exception e) { out.add('cloneNoId=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { a.addError('boom'); out.add('addError=ok,' + a.getErrors().size()); } catch (Exception e) { out.add('addError=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { a.addError('field boom', false); out.add('addErrorEscape=ok'); } catch (Exception e) { out.add('addErrorEscape=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = new Schema.Address(Street = 'x'); q.Street.addError('f'); out.add('fieldAddError=ok'); } catch (Exception e) { out.add('fieldAddError=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Database.DMLOptions o = new Database.DMLOptions(); o.allowFieldTruncation = true; Schema.Address n = new Schema.Address(ParentId = loc.Id, Street = 'opt'); n.setOptions(o); Database.SaveResult sr = Database.insert(n, o); out.add('dmlOptions=' + sr.isSuccess()); } catch (Exception e) { out.add('dmlOptions=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Database.DMLOptions o = new Database.DMLOptions(); o.duplicateRuleHeader.allowSave = true; Schema.Address n = new Schema.Address(ParentId = loc.Id, Street = 'dup'); Database.SaveResult sr = Database.insert(n, o); out.add('dupOptions=' + sr.isSuccess()); } catch (Exception e) { out.add('dupOptions=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('putSObject=' + 'skipped'); } catch (Exception e) { out.add('putSObject=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = new Schema.Address(Street = 'h'); out.add('hash=' + (q.hashCode() == q.hashCode()) + ',eq=' + q.equals(q)); } catch (Exception e) { out.add('hash=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = new Schema.Address(Street = 'v'); out.add('recalc=' + q.recalculateFormulas()); } catch (Exception e) { out.add('recalc=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = new Schema.Address(Street = 'ro'); out.add('quickAction=' + q.getQuickActionName()); } catch (Exception e) { out.add('quickAction=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = new Schema.Address(Street = 'del'); insert q; delete q; out.add('deleted=' + [SELECT COUNT() FROM Address WHERE Id = :q.Id]); } catch (Exception e) { out.add('deleted=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Schema.Address q = new Schema.Address(Street = 'str'); out.add('toString=' + String.valueOf(q).substring(0, 14)); } catch (Exception e) { out.add('toString=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
