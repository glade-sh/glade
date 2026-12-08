public class CurrencyDisplayEmptyProbe {
    public static Map<String, Map<String, String>> observe() {
        Savepoint save = Database.setSavepoint();
        Account blank = new Account(Name='Empty currency display probe');
        insert blank;
        Id accountId = blank.Id;
        SObject aliased = Database.query('SELECT FORMAT(AnnualRevenue) formatted FROM Account WHERE Id = :accountId');
        SObject unaliased = Database.query('SELECT FORMAT(AnnualRevenue) FROM Account WHERE Id = :accountId');
        SObject raw = Database.query('SELECT AnnualRevenue FROM Account WHERE Id = :accountId');
        Map<String, Map<String, String>> rows = new Map<String, Map<String, String>>{
            'aliased' => result(aliased, 'formatted'),
            'unaliased' => result(unaliased, 'AnnualRevenue'),
            'raw' => result(raw, 'AnnualRevenue')
        };
        Account populated = new Account(Name='Cleared currency display probe', AnnualRevenue=123);
        insert populated;
        Id clearedId = populated.Id;
        update new Account(Id=clearedId, AnnualRevenue=null);
        SObject clearedAliased = Database.query('SELECT FORMAT(AnnualRevenue) formatted FROM Account WHERE Id = :clearedId');
        SObject clearedUnaliased = Database.query('SELECT FORMAT(AnnualRevenue) FROM Account WHERE Id = :clearedId');
        SObject clearedRaw = Database.query('SELECT AnnualRevenue FROM Account WHERE Id = :clearedId');
        rows.put('clearedAliased', result(clearedAliased, 'formatted'));
        rows.put('clearedUnaliased', result(clearedUnaliased, 'AnnualRevenue'));
        rows.put('clearedRaw', result(clearedRaw, 'AnnualRevenue'));
        Database.rollback(save);
        return rows;
    }

    private static Map<String, String> result(SObject row, String field) {
        Map<String, Object> serialized = (Map<String, Object>) JSON.deserializeUntyped(JSON.serialize(row, true));
        String fieldValue;
        try {
            fieldValue = JSON.serialize(row.get(field));
        } catch (Exception e) {
            fieldValue = e.getTypeName() + ':' + e.getMessage();
        }
        return new Map<String, String>{
            'get' => fieldValue,
            'json' => serialized.containsKey(field) ? JSON.serialize(serialized.get(field)) : 'omitted'
        };
    }

    public static void emit() {
        Map<String, Map<String, String>> rows = observe();
        for (String shape : rows.keySet()) {
            System.debug('CURRENCY_EMPTY|' + shape + '|' + JSON.serialize(rows.get(shape)));
        }
    }
}
