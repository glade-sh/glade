@IsTest private class KeyReadTest {
    @IsTest static void reads() {
        List<String> notes = new List<String>();
        String valid = String.valueOf(UserInfo.getUserId());
        for (Boolean filled : new List<Boolean>{false, true}) {
            Map<Id,String> m = new Map<Id,String>();
            if (filled) m.put((Id)valid, 'ok');
            for (String key : new List<String>{'0'.rightPad(15,'0'), 'broken', null, valid}) {
                List<String> bits = new List<String>();
                try { bits.add(String.valueOf(m.containsKey(key))); }
                catch (Exception e) { bits.add(e.getTypeName()); }
                try { bits.add('' + m.get(key)); }
                catch (Exception e) { bits.add(e.getTypeName()); }
                try { bits.add('' + m.remove(key)); }
                catch (Exception e) { bits.add(e.getTypeName()); }
                notes.add(String.join(bits, ','));
            }
        }
        System.assert(false, 'OBS|' + String.join(notes, ' / '));
    }
}
