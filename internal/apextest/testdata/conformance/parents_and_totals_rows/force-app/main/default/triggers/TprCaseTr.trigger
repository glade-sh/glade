trigger TprCaseTr on Case (before insert, after insert, before update, after update) {
    if (TprLog.live) for (Case r : Trigger.new) {
        String at = (Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isInsert ? 'insert ' : 'update ') + r.Subject;
        try { TprLog.add(at + ' OwnerId set = ' + TprLog.v(r.OwnerId != null)); } catch (Exception e) { TprLog.fail(at + ' OwnerId set', e); }
        try { TprLog.add(at + ' Owner==null = ' + TprLog.v(r.Owner == null)); } catch (Exception e) { TprLog.fail(at + ' Owner==null', e); }
        try { TprLog.add(at + ' Owner = ' + TprLog.v(r.Owner)); } catch (Exception e) { TprLog.fail(at + ' Owner', e); }
        try { TprLog.add(at + ' Owner.Name = ' + TprLog.v(r.Owner.Name)); } catch (Exception e) { TprLog.fail(at + ' Owner.Name', e); }
        try { TprLog.add(at + ' Owner.Id==key = ' + TprLog.v(r.Owner.Id == r.OwnerId)); } catch (Exception e) { TprLog.fail(at + ' Owner.Id==key', e); }
        try { TprLog.add(at + ' Owner.Type = ' + TprLog.v(r.Owner.Type)); } catch (Exception e) { TprLog.fail(at + ' Owner.Type', e); }
        try { TprLog.add(at + ' getSObject(Owner) = ' + TprLog.v(r.getSObject('Owner'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(Owner)', e); }
        try { TprLog.add(at + ' Owner.FirstName = ' + TprLog.v(r.Owner.FirstName)); } catch (Exception e) { TprLog.fail(at + ' Owner.FirstName', e); }
    }
}