@IsTest
private class HolWishT {
    @IsTest static void run() {
        List<String> lines = new List<String>();
        { HolWish.start(); List<String> held = HolWish.common; HolWish.viaObject(); lines.add('held viaObject: ' + held.size()); }
        { HolWish.start(); List<String> held = HolWish.common; HolWish.viaStatic(); lines.add('held viaStatic: ' + held.size()); }
        { HolWish.start(); List<String> held = HolWish.common; HolWish.below(); lines.add('held below: ' + held.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.typed = HolWish.common; HolWish.viaObject(); lines.add('field viaObject: ' + h.typed.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.typed = HolWish.common; HolWish.viaStatic(); lines.add('field viaStatic: ' + h.typed.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.typed = HolWish.common; HolWish.below(); lines.add('field below: ' + h.typed.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.loosely = HolWish.common; HolWish.viaObject(); lines.add('object viaObject: ' + ((List<String>) h.loosely).size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.loosely = HolWish.common; HolWish.viaStatic(); lines.add('object viaStatic: ' + ((List<String>) h.loosely).size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.loosely = HolWish.common; HolWish.below(); lines.add('object below: ' + ((List<String>) h.loosely).size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.prop = HolWish.common; HolWish.viaObject(); lines.add('property viaObject: ' + h.prop.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.prop = HolWish.common; HolWish.viaStatic(); lines.add('property viaStatic: ' + h.prop.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.prop = HolWish.common; HolWish.below(); lines.add('property below: ' + h.prop.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.nextOne = new HolWish(); h.nextOne.typed = HolWish.common; HolWish.viaObject(); lines.add('nextField viaObject: ' + h.nextOne.typed.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.nextOne = new HolWish(); h.nextOne.typed = HolWish.common; HolWish.viaStatic(); lines.add('nextField viaStatic: ' + h.nextOne.typed.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.nextOne = new HolWish(); h.nextOne.typed = HolWish.common; HolWish.below(); lines.add('nextField below: ' + h.nextOne.typed.size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.all.add(HolWish.common); HolWish.viaObject(); lines.add('listOfObjects viaObject: ' + ((List<String>) h.all[0]).size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.all.add(HolWish.common); HolWish.viaStatic(); lines.add('listOfObjects viaStatic: ' + ((List<String>) h.all[0]).size()); }
        { HolWish.start(); HolWish h = new HolWish(); h.all.add(HolWish.common); HolWish.below(); lines.add('listOfObjects below: ' + ((List<String>) h.all[0]).size()); }
        { HolWish.start(); List<List<String>> h = new List<List<String>>{ HolWish.common }; HolWish.viaObject(); lines.add('nested viaObject: ' + h[0].size()); }
        { HolWish.start(); List<List<String>> h = new List<List<String>>{ HolWish.common }; HolWish.viaStatic(); lines.add('nested viaStatic: ' + h[0].size()); }
        { HolWish.start(); List<List<String>> h = new List<List<String>>{ HolWish.common }; HolWish.below(); lines.add('nested below: ' + h[0].size()); }
        { HolWish.start(); Map<String, List<String>> h = new Map<String, List<String>>{ 'a' => HolWish.common }; HolWish.viaObject(); lines.add('mapValue viaObject: ' + h.get('a').size()); }
        { HolWish.start(); Map<String, List<String>> h = new Map<String, List<String>>{ 'a' => HolWish.common }; HolWish.viaStatic(); lines.add('mapValue viaStatic: ' + h.get('a').size()); }
        { HolWish.start(); Map<String, List<String>> h = new Map<String, List<String>>{ 'a' => HolWish.common }; HolWish.below(); lines.add('mapValue below: ' + h.get('a').size()); }
        { HolWish.start(); List<HolWish> h = new List<HolWish>{ new HolWish() }; h[0].typed = HolWish.common; HolWish.viaObject(); lines.add('fieldInList viaObject: ' + h[0].typed.size()); }
        { HolWish.start(); List<HolWish> h = new List<HolWish>{ new HolWish() }; h[0].typed = HolWish.common; HolWish.viaStatic(); lines.add('fieldInList viaStatic: ' + h[0].typed.size()); }
        { HolWish.start(); List<HolWish> h = new List<HolWish>{ new HolWish() }; h[0].typed = HolWish.common; HolWish.below(); lines.add('fieldInList below: ' + h[0].typed.size()); }
        { HolWish.start(); HolWish.second = HolWish.common; HolWish.viaObject(); lines.add('secondStatic viaObject: ' + HolWish.second.size()); }
        { HolWish.start(); HolWish.second = HolWish.common; HolWish.viaStatic(); lines.add('secondStatic viaStatic: ' + HolWish.second.size()); }
        { HolWish.start(); HolWish.second = HolWish.common; HolWish.below(); lines.add('secondStatic below: ' + HolWish.second.size()); }
        { HolTypedSetString.start(); HolTypedSetString h = new HolTypedSetString(); h.typed = HolTypedSetString.common; h.loosely = HolTypedSetString.common; HolTypedSetString.viaObject(); lines.add('SetString viaObject: ' + h.typed.size() + ' ' + ((Set<String>) h.loosely).size()); }
        { HolTypedSetString.start(); HolTypedSetString h = new HolTypedSetString(); h.typed = HolTypedSetString.common; h.loosely = HolTypedSetString.common; HolTypedSetString.viaStatic(); lines.add('SetString viaStatic: ' + h.typed.size() + ' ' + ((Set<String>) h.loosely).size()); }
        { HolTypedMapStringString.start(); HolTypedMapStringString h = new HolTypedMapStringString(); h.typed = HolTypedMapStringString.common; h.loosely = HolTypedMapStringString.common; HolTypedMapStringString.viaObject(); lines.add('MapStringString viaObject: ' + h.typed.size() + ' ' + ((Map<String, String>) h.loosely).size()); }
        { HolTypedMapStringString.start(); HolTypedMapStringString h = new HolTypedMapStringString(); h.typed = HolTypedMapStringString.common; h.loosely = HolTypedMapStringString.common; HolTypedMapStringString.viaStatic(); lines.add('MapStringString viaStatic: ' + h.typed.size() + ' ' + ((Map<String, String>) h.loosely).size()); }
        { HolTypedListAccount.start(); HolTypedListAccount h = new HolTypedListAccount(); h.typed = HolTypedListAccount.common; h.loosely = HolTypedListAccount.common; HolTypedListAccount.viaObject(); lines.add('ListAccount viaObject: ' + h.typed.size() + ' ' + ((List<Account>) h.loosely).size()); }
        { HolTypedListAccount.start(); HolTypedListAccount h = new HolTypedListAccount(); h.typed = HolTypedListAccount.common; h.loosely = HolTypedListAccount.common; HolTypedListAccount.viaStatic(); lines.add('ListAccount viaStatic: ' + h.typed.size() + ' ' + ((List<Account>) h.loosely).size()); }
        { HolTypedListHolWish.start(); HolTypedListHolWish h = new HolTypedListHolWish(); h.typed = HolTypedListHolWish.common; h.loosely = HolTypedListHolWish.common; HolTypedListHolWish.viaObject(); lines.add('ListHolWish viaObject: ' + h.typed.size() + ' ' + ((List<HolWish>) h.loosely).size()); }
        { HolTypedListHolWish.start(); HolTypedListHolWish h = new HolTypedListHolWish(); h.typed = HolTypedListHolWish.common; h.loosely = HolTypedListHolWish.common; HolTypedListHolWish.viaStatic(); lines.add('ListHolWish viaStatic: ' + h.typed.size() + ' ' + ((List<HolWish>) h.loosely).size()); }
        System.assert(false, 'ROWS\n' + String.join(lines, '\n'));
    }
}
