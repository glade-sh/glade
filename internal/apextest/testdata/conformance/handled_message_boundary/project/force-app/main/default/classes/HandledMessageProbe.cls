public class HandledMessageProbe {
    public static Map<String,Object> observe() {
        Map<String,Object> observed = new Map<String,Object>();
        if (Test.isRunningTest()) {
            try { throw new AuraHandledException('Owned detail'); }
            catch (AuraHandledException error) { observed.put('thrown',error.getMessage()); }
            try {
                try { throw new AuraHandledException('Owned inner detail'); }
                catch (AuraHandledException error) { throw new AuraHandledException('Owned outer detail ' + error.getMessage()); }
            } catch (AuraHandledException error) { observed.put('wrapped',error.getMessage()); }
            try {
                AuraHandledException error = new AuraHandledException('Owned detail');
                error.setMessage('Owned replacement');
                throw error;
            } catch (AuraHandledException error) { observed.put('explicit',error.getMessage()); }
            AuraHandledException probe = new AuraHandledException('Owned constructor');
            observed.put('before_get', probe.getMessage());
            observed.put('before_string', probe.toString());
            observed.put('before_value', String.valueOf(probe));
            try {
                throw probe;
            } catch (Exception error) {
                observed.put('after_get', error.getMessage());
                observed.put('after_string', error.toString());
                observed.put('after_value', String.valueOf(error));
            }
            observed.put('alias_get', probe.getMessage());
            probe.setMessage('Owned replacement');
            observed.put('set_get', probe.getMessage());
            observed.put('set_string', probe.toString());
            try {
                throw probe;
            } catch (AuraHandledException error) {
                observed.put('after_set_get', error.getMessage());
                observed.put('after_set_string', error.toString());
                observed.put('after_set_value', String.valueOf(error));
            }
        } else observed.put('context','anonymous');
        Map<String,List<String>> responses = new Map<String,List<String>>{'owned_first'=>new List<String>{'result'}};
        List<String> fallback = new List<String>();
        observed.put('different_key', responses.containsKey('owned_second') ? responses.get('owned_second') : fallback);
        return observed;
    }
}
