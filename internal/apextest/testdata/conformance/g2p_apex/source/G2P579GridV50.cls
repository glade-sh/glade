@IsTest private class G2P579GridV50 { @IsTest static void probe() {
    Map<String,String> vals=new Map<String,String>();
    List<String> letters=new List<String>{'0','a','!','#','é'};
    for (String fifth : letters) {
        for (String seventh : letters) {
            String raw='a010'+fifth+'0'+seventh+'00000001';
            try { Id item=raw; vals.put(fifth+seventh,'ok|'+String.valueOf(item)); }
            catch(Exception e) { vals.put(fifth+seventh,e.getTypeName()+'|'+e.getMessage()); }
        }
    }
    for(String raw:new List<String>{'!!!!!!!!!!!!!!!','###############','a010!!!!!!!!!!!','!010!0!00000001',
        '!!!!a!a!!!!!!!!','0000!0!00000001','0010!0!00000001','a010a0a00000001','a010!0#00000001'}) {
        try { Id item=raw; vals.put(raw,'ok|'+String.valueOf(item)); }
        catch(Exception e) { vals.put(raw,e.getTypeName()+'|'+e.getMessage()); }
    }
    System.assert(false,'G2P|'+JSON.serialize(vals));
    } }