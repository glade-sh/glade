@IsTest private class FvSix {
    static String up(Exception e) { String s = e.getTypeName() + ' {' + e.getMessage() + '}'; if (e.getCause() != null) s += ' cause ' + e.getCause().getTypeName() + ' {' + e.getCause().getMessage() + '}'; return s; }
    static void act(String f, String k) { Flow.Interview i = Flow.Interview.createInterview(f, new Map<String, Object>{ 'kind' => k }); String r; try { i.start(); r = 'no exception'; } catch (FvAct.ActException e) { r = 'caught as its own type ' + up(e); } catch (DmlException e) { r = 'caught as DmlException ' + up(e); } catch (Exception e) { r = 'caught as Exception ' + up(e); } if (f == 'F6_fault') r += ' | fault ' + i.getVariableValue('fault'); System.assert(false, 'OBS ' + r); }
    static void vals(Map<String, Object> m) { String r; List<String> o = new List<String>(); try { Flow.Interview i = Flow.Interview.createInterview('F6_noValues', m); i.start(); for (String v : new List<String>{ 'vString', 'vNumber', 'vCurrency', 'vDate', 'vDateTime', 'vBoolean', 'vPicklist', 'vList', 'vRecord' }) { Object x = i.getVariableValue(v); o.add(v + '=' + (x == null ? 'null' : JSON.serialize(x))); } FvOut__c s = [SELECT OutT__c, OutN__c, OutCur__c, OutDay__c, OutAt__c, OutBox__c, OutPick__c FROM FvOut__c LIMIT 1]; r = String.join(o, ' ') + ' | stored T=' + s.OutT__c + ' N=' + s.OutN__c + ' Cur=' + s.OutCur__c + ' Day=' + s.OutDay__c + ' At=' + s.OutAt__c + ' Box=' + s.OutBox__c + ' Pick=' + s.OutPick__c; } catch (Exception e) { r = 'threw ' + up(e); } System.assert(false, 'OBS ' + r); }
    @IsTest static void throw_custom() { act('F6_throw', 'custom'); }
    @IsTest static void throw_npe() { act('F6_throw', 'npe'); }
    @IsTest static void throw_dml() { act('F6_throw', 'dml'); }
    @IsTest static void throw_query() { act('F6_throw', 'query'); }
    @IsTest static void throw_argument() { act('F6_throw', 'argument'); }
    @IsTest static void fault_custom() { act('F6_fault', 'custom'); }
    @IsTest static void fault_npe() { act('F6_fault', 'npe'); }
    @IsTest static void fault_dml() { act('F6_fault', 'dml'); }
    @IsTest static void fault_query() { act('F6_fault', 'query'); }
    @IsTest static void fault_argument() { act('F6_fault', 'argument'); }
    @IsTest static void flowDml() { String r; try { Flow.Interview.createInterview('F6_flowDml', new Map<String, Object>()).start(); r = 'no exception'; } catch (Exception e) { r = up(e); } System.assert(false, 'OBS ' + r); }
    @IsTest static void values_none() { vals(new Map<String, Object>()); }
    @IsTest static void values_null() { vals(new Map<String, Object>{ 'vString' => null, 'vNumber' => null, 'vCurrency' => null, 'vDate' => null, 'vDateTime' => null, 'vBoolean' => null, 'vPicklist' => null }); }
    @IsTest static void values_given() { vals(new Map<String, Object>{ 'vString' => 'a', 'vNumber' => 1.5, 'vCurrency' => 2.5, 'vDate' => Date.newInstance(2026, 1, 5), 'vDateTime' => Datetime.newInstanceGmt(2026, 1, 5, 2, 30, 0), 'vBoolean' => true, 'vPicklist' => 'a', 'vList' => new List<String>{ 'a', 'b' } }); }
}
