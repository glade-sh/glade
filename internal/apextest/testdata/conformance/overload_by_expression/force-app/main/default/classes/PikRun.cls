public class PikRun {
    public static String rows;
    public static String records;
    public static void inClass() {
        rows += '\nall, Trigger.new: ' + PikAll.f(Trigger.new);
        rows += '\nall, Trigger.new[0]: ' + PikAll.f(Trigger.new[0]);
        rows += '\nall, Trigger.new.get(0): ' + PikAll.f(Trigger.new.get(0));
        rows += '\nall, Trigger.new.clone(): ' + PikAll.f(Trigger.new.clone());
        rows += '\nall, Trigger.new.deepClone(): ' + PikAll.f(Trigger.new.deepClone());
        rows += '\nall, Trigger.new[0].clone(): ' + PikAll.f(Trigger.new[0].clone());
        rows += '\nall, Trigger.new[0].get(Name): ' + PikAll.f(Trigger.new[0].get('Name'));
        rows += '\nall, Trigger.size: ' + PikAll.f(Trigger.size);
        rows += '\nall, Trigger.operationType: ' + PikAll.f(Trigger.operationType);
        rows += '\nall, Trigger.isBefore: ' + PikAll.f(Trigger.isBefore);
        rows += '\nall, Trigger.old: ' + PikAll.f(Trigger.old);
        rows += '\nall, Trigger.old[0]: ' + PikAll.f(Trigger.old[0]);
        rows += '\nall, Trigger.newMap: ' + PikAll.f(Trigger.newMap);
        rows += '\nall, Trigger.oldMap: ' + PikAll.f(Trigger.oldMap);
        rows += '\nall, Trigger.newMap.get(Trigger.new[0].Id): ' + PikAll.f(Trigger.newMap.get(Trigger.new[0].Id));
        rows += '\nall, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikAll.f(Trigger.oldMap.get(Trigger.new[0].Id));
        rows += '\nall, Trigger.newMap.values(): ' + PikAll.f(Trigger.newMap.values());
        rows += '\nall, Trigger.newMap.keySet(): ' + PikAll.f(Trigger.newMap.keySet());
        rows += '\nall, Trigger.oldMap.values(): ' + PikAll.f(Trigger.oldMap.values());
        rows += '\nall, Trigger.newMap.clone(): ' + PikAll.f(Trigger.newMap.clone());
        rows += '\nwide, Trigger.new: ' + PikWide.f(Trigger.new);
        rows += '\nwide, Trigger.new[0]: ' + PikWide.f(Trigger.new[0]);
        rows += '\nwide, Trigger.new.get(0): ' + PikWide.f(Trigger.new.get(0));
        rows += '\nwide, Trigger.new.clone(): ' + PikWide.f(Trigger.new.clone());
        rows += '\nwide, Trigger.new.deepClone(): ' + PikWide.f(Trigger.new.deepClone());
        rows += '\nwide, Trigger.new[0].clone(): ' + PikWide.f(Trigger.new[0].clone());
        rows += '\nwide, Trigger.new[0].get(Name): ' + PikWide.f(Trigger.new[0].get('Name'));
        rows += '\nwide, Trigger.size: ' + PikWide.f(Trigger.size);
        rows += '\nwide, Trigger.operationType: ' + PikWide.f(Trigger.operationType);
        rows += '\nwide, Trigger.isBefore: ' + PikWide.f(Trigger.isBefore);
        rows += '\nwide, Trigger.old: ' + PikWide.f(Trigger.old);
        rows += '\nwide, Trigger.old[0]: ' + PikWide.f(Trigger.old[0]);
        rows += '\nwide, Trigger.newMap: ' + PikWide.f(Trigger.newMap);
        rows += '\nwide, Trigger.oldMap: ' + PikWide.f(Trigger.oldMap);
        rows += '\nwide, Trigger.newMap.get(Trigger.new[0].Id): ' + PikWide.f(Trigger.newMap.get(Trigger.new[0].Id));
        rows += '\nwide, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikWide.f(Trigger.oldMap.get(Trigger.new[0].Id));
        rows += '\nwide, Trigger.newMap.values(): ' + PikWide.f(Trigger.newMap.values());
        rows += '\nwide, Trigger.newMap.keySet(): ' + PikWide.f(Trigger.newMap.keySet());
        rows += '\nwide, Trigger.oldMap.values(): ' + PikWide.f(Trigger.oldMap.values());
        rows += '\nwide, Trigger.newMap.clone(): ' + PikWide.f(Trigger.newMap.clone());
        rows += '\nnarrow, Trigger.new: ' + PikNarrow.f(Trigger.new);
        rows += '\nnarrow, Trigger.new[0]: ' + PikNarrow.f(Trigger.new[0]);
        rows += '\nnarrow, Trigger.new.get(0): ' + PikNarrow.f(Trigger.new.get(0));
        rows += '\nnarrow, Trigger.new.clone(): ' + PikNarrow.f(Trigger.new.clone());
        rows += '\nnarrow, Trigger.new.deepClone(): ' + PikNarrow.f(Trigger.new.deepClone());
        rows += '\nnarrow, Trigger.new[0].clone(): ' + PikNarrow.f(Trigger.new[0].clone());
        rows += '\nnarrow, Trigger.new[0].get(Name): ' + PikNarrow.f(Trigger.new[0].get('Name'));
        rows += '\nnarrow, Trigger.size: ' + PikNarrow.f(Trigger.size);
        rows += '\nnarrow, Trigger.operationType: ' + PikNarrow.f(Trigger.operationType);
        rows += '\nnarrow, Trigger.isBefore: ' + PikNarrow.f(Trigger.isBefore);
        rows += '\nnarrow, Trigger.old: ' + PikNarrow.f(Trigger.old);
        rows += '\nnarrow, Trigger.old[0]: ' + PikNarrow.f(Trigger.old[0]);
        rows += '\nnarrow, Trigger.newMap: ' + PikNarrow.f(Trigger.newMap);
        rows += '\nnarrow, Trigger.oldMap: ' + PikNarrow.f(Trigger.oldMap);
        rows += '\nnarrow, Trigger.newMap.get(Trigger.new[0].Id): ' + PikNarrow.f(Trigger.newMap.get(Trigger.new[0].Id));
        rows += '\nnarrow, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikNarrow.f(Trigger.oldMap.get(Trigger.new[0].Id));
        rows += '\nnarrow, Trigger.newMap.values(): ' + PikNarrow.f(Trigger.newMap.values());
        rows += '\nnarrow, Trigger.newMap.keySet(): ' + PikNarrow.f(Trigger.newMap.keySet());
        rows += '\nnarrow, Trigger.oldMap.values(): ' + PikNarrow.f(Trigger.oldMap.values());
        rows += '\nnarrow, Trigger.newMap.clone(): ' + PikNarrow.f(Trigger.newMap.clone());
        rows += '\nother, Trigger.new: ' + PikOther.f(Trigger.new);
        rows += '\nother, Trigger.new[0]: ' + PikOther.f(Trigger.new[0]);
        rows += '\nother, Trigger.new.get(0): ' + PikOther.f(Trigger.new.get(0));
        rows += '\nother, Trigger.new.clone(): ' + PikOther.f(Trigger.new.clone());
        rows += '\nother, Trigger.new.deepClone(): ' + PikOther.f(Trigger.new.deepClone());
        rows += '\nother, Trigger.new[0].clone(): ' + PikOther.f(Trigger.new[0].clone());
        rows += '\nother, Trigger.new[0].get(Name): ' + PikOther.f(Trigger.new[0].get('Name'));
        rows += '\nother, Trigger.size: ' + PikOther.f(Trigger.size);
        rows += '\nother, Trigger.operationType: ' + PikOther.f(Trigger.operationType);
        rows += '\nother, Trigger.isBefore: ' + PikOther.f(Trigger.isBefore);
        rows += '\nother, Trigger.old: ' + PikOther.f(Trigger.old);
        rows += '\nother, Trigger.old[0]: ' + PikOther.f(Trigger.old[0]);
        rows += '\nother, Trigger.newMap: ' + PikOther.f(Trigger.newMap);
        rows += '\nother, Trigger.oldMap: ' + PikOther.f(Trigger.oldMap);
        rows += '\nother, Trigger.newMap.get(Trigger.new[0].Id): ' + PikOther.f(Trigger.newMap.get(Trigger.new[0].Id));
        rows += '\nother, Trigger.oldMap.get(Trigger.new[0].Id): ' + PikOther.f(Trigger.oldMap.get(Trigger.new[0].Id));
        rows += '\nother, Trigger.newMap.values(): ' + PikOther.f(Trigger.newMap.values());
        rows += '\nother, Trigger.newMap.keySet(): ' + PikOther.f(Trigger.newMap.keySet());
        rows += '\nother, Trigger.oldMap.values(): ' + PikOther.f(Trigger.oldMap.values());
        rows += '\nother, Trigger.newMap.clone(): ' + PikOther.f(Trigger.newMap.clone());
        for (SObject each : Trigger.new) {
            rows += '\nall, for SObject: ' + PikAll.f(each);
        }
        for (SObject each : Trigger.new) {
            rows += '\nwide, for SObject: ' + PikWide.f(each);
        }
        for (SObject each : Trigger.new) {
            rows += '\nnarrow, for SObject: ' + PikNarrow.f(each);
        }
    }
    public static void given(List<Account> n, Map<Id, Account> m, List<SObject> l) {
        rows += '\nall, given n: ' + PikAll.f(n);
        rows += '\nall, given m: ' + PikAll.f(m);
        rows += '\nall, given l: ' + PikAll.f(l);
        rows += '\nall, given n[0]: ' + PikAll.f(n[0]);
        rows += '\nall, given l[0]: ' + PikAll.f(l[0]);
        rows += '\nwide, given n: ' + PikWide.f(n);
        rows += '\nwide, given m: ' + PikWide.f(m);
        rows += '\nwide, given l: ' + PikWide.f(l);
        rows += '\nwide, given n[0]: ' + PikWide.f(n[0]);
        rows += '\nwide, given l[0]: ' + PikWide.f(l[0]);
        rows += '\nnarrow, given n: ' + PikNarrow.f(n);
        rows += '\nnarrow, given m: ' + PikNarrow.f(m);
        rows += '\nnarrow, given l: ' + PikNarrow.f(l);
        rows += '\nnarrow, given n[0]: ' + PikNarrow.f(n[0]);
        rows += '\nnarrow, given l[0]: ' + PikNarrow.f(l[0]);
    }
}
