List<SObject> records = new List<SObject>{new Account(Name='Gate compile control')};
if (records.isEmpty()) {
    Database.insertAsync(records, new GateCallback(), AccessLevel.USER_MODE);
}
