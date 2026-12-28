@IsTest private class TriggerReadTest {
    @IsTest static void plainBind() { insert new Account(Name='plain'); }
    @IsTest static void qualifiedBind() { insert new Account(Name='qualified'); }
    @IsTest static void directRead() { insert new Account(Name='field'); }
    @IsTest static void methodCall() { insert new Account(Name='method'); }
    @IsTest static void directWrite() { insert new Account(Name='write'); }
}
