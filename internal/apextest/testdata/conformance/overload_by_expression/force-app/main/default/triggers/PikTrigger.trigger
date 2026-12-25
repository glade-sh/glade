trigger PikTrigger on Account (before update) {
    if (PikRun.records == 'body') {
        PikRun.rows += '\nall, Trigger.new: ' + PikAll.f(Trigger.new);
        PikRun.rows += '\nall, Trigger.new[0]: ' + PikAll.f(Trigger.new[0]);
        PikRun.rows += '\nall, Trigger.new.get(0): ' + PikAll.f(Trigger.new.get(0));
        PikRun.rows += '\nall, Trigger.new.clone(): ' + PikAll.f(Trigger.new.clone());
        PikRun.rows += '\nall, Trigger.new.deepClone(): ' + PikAll.f(Trigger.new.deepClone());
        PikRun.rows += '\nall, Trigger.new[0].clone(): ' + PikAll.f(Trigger.new[0].clone());
        PikRun.rows += '\nall, Trigger.new[0].Name: ' + PikAll.f(Trigger.new[0].Name);
        PikRun.rows += '\nall, Trigger.new[0].get(Name): ' + PikAll.f(Trigger.new[0].get('Name'));
        PikRun.rows += '\nall, Trigger.size: ' + PikAll.f(Trigger.size);
        PikRun.rows += '\nall, Trigger.operationType: ' + PikAll.f(Trigger.operationType);
        PikRun.rows += '\nall, Trigger.isBefore: ' + PikAll.f(Trigger.isBefore);
        PikRun.rows += '\nall, Trigger.old: ' + PikAll.f(Trigger.old);
        PikRun.rows += '\nall, Trigger.old[0]: ' + PikAll.f(Trigger.old[0]);
        PikRun.rows += '\nall, Trigger.newMap: ' + PikAll.f(Trigger.newMap);
        PikRun.rows += '\nall, Trigger.oldMap: ' + PikAll.f(Trigger.oldMap);
        PikRun.rows += '\nall, Trigger.newMap.get(Trigger.new[0].Id): ' + PikAll.f(Trigger.newMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nall, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikAll.f(Trigger.oldMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nall, Trigger.newMap.values(): ' + PikAll.f(Trigger.newMap.values());
        PikRun.rows += '\nall, Trigger.newMap.keySet(): ' + PikAll.f(Trigger.newMap.keySet());
        PikRun.rows += '\nall, Trigger.oldMap.values(): ' + PikAll.f(Trigger.oldMap.values());
        PikRun.rows += '\nall, Trigger.newMap.clone(): ' + PikAll.f(Trigger.newMap.clone());
        PikRun.rows += '\nwide, Trigger.new: ' + PikWide.f(Trigger.new);
        PikRun.rows += '\nwide, Trigger.new[0]: ' + PikWide.f(Trigger.new[0]);
        PikRun.rows += '\nwide, Trigger.new.get(0): ' + PikWide.f(Trigger.new.get(0));
        PikRun.rows += '\nwide, Trigger.new.clone(): ' + PikWide.f(Trigger.new.clone());
        PikRun.rows += '\nwide, Trigger.new.deepClone(): ' + PikWide.f(Trigger.new.deepClone());
        PikRun.rows += '\nwide, Trigger.new[0].clone(): ' + PikWide.f(Trigger.new[0].clone());
        PikRun.rows += '\nwide, Trigger.new[0].Name: ' + PikWide.f(Trigger.new[0].Name);
        PikRun.rows += '\nwide, Trigger.new[0].get(Name): ' + PikWide.f(Trigger.new[0].get('Name'));
        PikRun.rows += '\nwide, Trigger.size: ' + PikWide.f(Trigger.size);
        PikRun.rows += '\nwide, Trigger.operationType: ' + PikWide.f(Trigger.operationType);
        PikRun.rows += '\nwide, Trigger.isBefore: ' + PikWide.f(Trigger.isBefore);
        PikRun.rows += '\nwide, Trigger.old: ' + PikWide.f(Trigger.old);
        PikRun.rows += '\nwide, Trigger.old[0]: ' + PikWide.f(Trigger.old[0]);
        PikRun.rows += '\nwide, Trigger.newMap: ' + PikWide.f(Trigger.newMap);
        PikRun.rows += '\nwide, Trigger.oldMap: ' + PikWide.f(Trigger.oldMap);
        PikRun.rows += '\nwide, Trigger.newMap.get(Trigger.new[0].Id): ' + PikWide.f(Trigger.newMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nwide, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikWide.f(Trigger.oldMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nwide, Trigger.newMap.values(): ' + PikWide.f(Trigger.newMap.values());
        PikRun.rows += '\nwide, Trigger.newMap.keySet(): ' + PikWide.f(Trigger.newMap.keySet());
        PikRun.rows += '\nwide, Trigger.oldMap.values(): ' + PikWide.f(Trigger.oldMap.values());
        PikRun.rows += '\nwide, Trigger.newMap.clone(): ' + PikWide.f(Trigger.newMap.clone());
        PikRun.rows += '\nnarrow, Trigger.new: ' + PikNarrow.f(Trigger.new);
        PikRun.rows += '\nnarrow, Trigger.new[0]: ' + PikNarrow.f(Trigger.new[0]);
        PikRun.rows += '\nnarrow, Trigger.new.get(0): ' + PikNarrow.f(Trigger.new.get(0));
        PikRun.rows += '\nnarrow, Trigger.new.clone(): ' + PikNarrow.f(Trigger.new.clone());
        PikRun.rows += '\nnarrow, Trigger.new.deepClone(): ' + PikNarrow.f(Trigger.new.deepClone());
        PikRun.rows += '\nnarrow, Trigger.new[0].clone(): ' + PikNarrow.f(Trigger.new[0].clone());
        PikRun.rows += '\nnarrow, Trigger.new[0].Name: ' + PikNarrow.f(Trigger.new[0].Name);
        PikRun.rows += '\nnarrow, Trigger.new[0].get(Name): ' + PikNarrow.f(Trigger.new[0].get('Name'));
        PikRun.rows += '\nnarrow, Trigger.size: ' + PikNarrow.f(Trigger.size);
        PikRun.rows += '\nnarrow, Trigger.operationType: ' + PikNarrow.f(Trigger.operationType);
        PikRun.rows += '\nnarrow, Trigger.isBefore: ' + PikNarrow.f(Trigger.isBefore);
        PikRun.rows += '\nnarrow, Trigger.old: ' + PikNarrow.f(Trigger.old);
        PikRun.rows += '\nnarrow, Trigger.old[0]: ' + PikNarrow.f(Trigger.old[0]);
        PikRun.rows += '\nnarrow, Trigger.newMap: ' + PikNarrow.f(Trigger.newMap);
        PikRun.rows += '\nnarrow, Trigger.oldMap: ' + PikNarrow.f(Trigger.oldMap);
        PikRun.rows += '\nnarrow, Trigger.newMap.get(Trigger.new[0].Id): ' + PikNarrow.f(Trigger.newMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nnarrow, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikNarrow.f(Trigger.oldMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nnarrow, Trigger.newMap.values(): ' + PikNarrow.f(Trigger.newMap.values());
        PikRun.rows += '\nnarrow, Trigger.newMap.keySet(): ' + PikNarrow.f(Trigger.newMap.keySet());
        PikRun.rows += '\nnarrow, Trigger.oldMap.values(): ' + PikNarrow.f(Trigger.oldMap.values());
        PikRun.rows += '\nnarrow, Trigger.newMap.clone(): ' + PikNarrow.f(Trigger.newMap.clone());
        PikRun.rows += '\nother, Trigger.new: ' + PikOther.f(Trigger.new);
        PikRun.rows += '\nother, Trigger.new[0]: ' + PikOther.f(Trigger.new[0]);
        PikRun.rows += '\nother, Trigger.new.get(0): ' + PikOther.f(Trigger.new.get(0));
        PikRun.rows += '\nother, Trigger.new.clone(): ' + PikOther.f(Trigger.new.clone());
        PikRun.rows += '\nother, Trigger.new.deepClone(): ' + PikOther.f(Trigger.new.deepClone());
        PikRun.rows += '\nother, Trigger.new[0].clone(): ' + PikOther.f(Trigger.new[0].clone());
        PikRun.rows += '\nother, Trigger.new[0].Name: ' + PikOther.f(Trigger.new[0].Name);
        PikRun.rows += '\nother, Trigger.new[0].get(Name): ' + PikOther.f(Trigger.new[0].get('Name'));
        PikRun.rows += '\nother, Trigger.size: ' + PikOther.f(Trigger.size);
        PikRun.rows += '\nother, Trigger.operationType: ' + PikOther.f(Trigger.operationType);
        PikRun.rows += '\nother, Trigger.isBefore: ' + PikOther.f(Trigger.isBefore);
        PikRun.rows += '\nother, Trigger.old: ' + PikOther.f(Trigger.old);
        PikRun.rows += '\nother, Trigger.old[0]: ' + PikOther.f(Trigger.old[0]);
        PikRun.rows += '\nother, Trigger.newMap: ' + PikOther.f(Trigger.newMap);
        PikRun.rows += '\nother, Trigger.oldMap: ' + PikOther.f(Trigger.oldMap);
        PikRun.rows += '\nother, Trigger.newMap.get(Trigger.new[0].Id): ' + PikOther.f(Trigger.newMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nother, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikOther.f(Trigger.oldMap.get(Trigger.new[0].Id));
        PikRun.rows += '\nother, Trigger.newMap.values(): ' + PikOther.f(Trigger.newMap.values());
        PikRun.rows += '\nother, Trigger.newMap.keySet(): ' + PikOther.f(Trigger.newMap.keySet());
        PikRun.rows += '\nother, Trigger.oldMap.values(): ' + PikOther.f(Trigger.oldMap.values());
        PikRun.rows += '\nother, Trigger.newMap.clone(): ' + PikOther.f(Trigger.newMap.clone());
        for (Account each : Trigger.new) {
            PikRun.rows += '\nall, for Account: ' + PikAll.f(each);
        }
        for (Account each : Trigger.new) {
            PikRun.rows += '\nwide, for Account: ' + PikWide.f(each);
        }
        for (Account each : Trigger.new) {
            PikRun.rows += '\nnarrow, for Account: ' + PikNarrow.f(each);
        }
        for (SObject each : Trigger.new) {
            PikRun.rows += '\nall, for SObject: ' + PikAll.f(each);
        }
        for (SObject each : Trigger.new) {
            PikRun.rows += '\nwide, for SObject: ' + PikWide.f(each);
        }
        for (SObject each : Trigger.new) {
            PikRun.rows += '\nnarrow, for SObject: ' + PikNarrow.f(each);
        }
    }
    if (PikRun.records == 'class') {
        PikRun.inClass();
    }
    if (PikRun.records == 'given') {
        PikRun.given(Trigger.new, Trigger.newMap, Trigger.new);
    }
}
