@IsTest private class Simple42C24 { @IsTest static void run() { SimpleHolder_42 value = new SimpleHolder_42(); SimpleHolder_42.Instance = value; System.assert(false, 'MIXED_RAN'); } }
