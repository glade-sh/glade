trigger HolRowTrigger on HolRow__c (before insert) {
    if (HolJob.active) {
        HolJob.kept.add(9); HolJob.triggerRows = Trigger.new; Boolean adds = Trigger.new[0].Name == 'adds'; Trigger.new[0].Name = 'from trigger';
        HolJob.trail += 'static ' + HolJob.kept + ' object ' + HolJob.keptObject + ' rows ' + HolJob.rows[0].Name + ' same ' + (HolJob.rows === Trigger.new) + ' ';
        if (adds) { try { Trigger.new.add(new HolRow__c(Name = 'b')); HolJob.trail += 'added'; } catch (Exception e) { HolJob.trail += e.getTypeName() + ' ' + e.getMessage(); } }
    }
}
