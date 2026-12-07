@IsTest
private class ChunkDiagnosticTest {
    @IsTest
    static void observe() {
        List<String> observations = new List<String>();
        for (String operation : new List<String>{'insert', 'update'}) {
            for (String timing : new List<String>{'Before', 'After'}) {
                for (Integer count : new List<Integer>{3, 202}) {
                    for (String mode : new List<String>{'statement', 'all', 'partial'}) {
                        List<Account> rows = new List<Account>();
                        for (Integer i = 0; i < count; i++) {
                            rows.add(new Account(Name = i == count - 1 ? timing + ' chunk fault' : 'Chunk control'));
                        }
                        Boolean updating = operation == 'update';
                        if (updating) {
                            List<Account> stored = new List<Account>();
                            for (Integer i = 0; i < count; i++) {
                                stored.add(new Account(Name = 'Chunk control'));
                            }
                            insert stored;
                            for (Integer i = 0; i < count; i++) {
                                rows[i].Id = stored[i].Id;
                            }
                        }
                        String key = operation + '/' + timing + '/' + count + '/' + mode;
                        try {
                            if (mode == 'statement') {
                                if (updating) {
                                    update rows;
                                } else {
                                    insert rows;
                                }
                            } else if (mode == 'all') {
                                if (updating) {
                                    Database.update(rows, true);
                                } else {
                                    Database.insert(rows, true);
                                }
                            } else {
                                List<Database.SaveResult> results = updating ? Database.update(rows, false) : Database.insert(rows, false);
                                List<String> failures = new List<String>();
                                for (Integer i = 0; i < results.size(); i++) {
                                    if (!results[i].isSuccess()) {
                                        failures.add(String.valueOf(i));
                                    }
                                }
                                observations.add(key + '/' + String.join(failures, ',') + '/' + results[results.size() - 1].getErrors()[0].getStatusCode());
                            }
                        } catch (DmlException e) {
                            List<String> indexes = new List<String>();
                            for (Integer i = 0; i < e.getNumDml(); i++) {
                                indexes.add(String.valueOf(e.getDmlIndex(i)));
                            }
                            Integer labelStart = e.getMessage().indexOf('row ');
                            String label = labelStart < 0 ? 'missing' : e.getMessage().substring(labelStart + 4).split('[^0-9]')[0];
                            observations.add(key + '/' + label + '/' + String.join(indexes, ',') + '/' + e.getDmlStatusCode(0));
                        }
                    }
                }
            }
        }
        Assert.fail('OBS|' + JSON.serialize(observations));
    }
}
