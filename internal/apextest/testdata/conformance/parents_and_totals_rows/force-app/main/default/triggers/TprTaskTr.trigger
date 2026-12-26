trigger TprTaskTr on Task (before insert, after insert, before update, after update) {
    if (TprLog.live) for (Task r : Trigger.new) {
        String at = (Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isInsert ? 'insert ' : 'update ') + r.Subject;
        try { TprLog.add(at + ' Who==null = ' + TprLog.v(r.Who == null)); } catch (Exception e) { TprLog.fail(at + ' Who==null', e); }
        try { TprLog.add(at + ' Who = ' + TprLog.v(r.Who)); } catch (Exception e) { TprLog.fail(at + ' Who', e); }
        try { TprLog.add(at + ' Who.Name = ' + TprLog.v(r.Who.Name)); } catch (Exception e) { TprLog.fail(at + ' Who.Name', e); }
        try { TprLog.add(at + ' Who.Id==key = ' + TprLog.v(r.Who.Id == r.WhoId)); } catch (Exception e) { TprLog.fail(at + ' Who.Id==key', e); }
        try { TprLog.add(at + ' Who.Type = ' + TprLog.v(r.Who.Type)); } catch (Exception e) { TprLog.fail(at + ' Who.Type', e); }
        try { TprLog.add(at + ' getSObject(Who) = ' + TprLog.v(r.getSObject('Who'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(Who)', e); }
        try { TprLog.add(at + ' Who.FirstName = ' + TprLog.v(r.Who.FirstName)); } catch (Exception e) { TprLog.fail(at + ' Who.FirstName', e); }
        try { TprLog.add(at + ' What==null = ' + TprLog.v(r.What == null)); } catch (Exception e) { TprLog.fail(at + ' What==null', e); }
        try { TprLog.add(at + ' What = ' + TprLog.v(r.What)); } catch (Exception e) { TprLog.fail(at + ' What', e); }
        try { TprLog.add(at + ' What.Name = ' + TprLog.v(r.What.Name)); } catch (Exception e) { TprLog.fail(at + ' What.Name', e); }
        try { TprLog.add(at + ' What.Id==key = ' + TprLog.v(r.What.Id == r.WhatId)); } catch (Exception e) { TprLog.fail(at + ' What.Id==key', e); }
        try { TprLog.add(at + ' What.Type = ' + TprLog.v(r.What.Type)); } catch (Exception e) { TprLog.fail(at + ' What.Type', e); }
        try { TprLog.add(at + ' getSObject(What) = ' + TprLog.v(r.getSObject('What'))); } catch (Exception e) { TprLog.fail(at + ' getSObject(What)', e); }
        try { TprLog.add(at + ' Owner.Name = ' + TprLog.v(r.Owner.Name)); } catch (Exception e) { TprLog.fail(at + ' Owner.Name', e); }
        try { TprLog.add(at + ' Owner.FirstName = ' + TprLog.v(r.Owner.FirstName)); } catch (Exception e) { TprLog.fail(at + ' Owner.FirstName', e); }
    }
}