@IsTest private class FieldReceiverTest {
    @IsTest static void alone() { insert new Account(Name='alone'); }
    @IsTest static void identity() { insert new Account(Name='identity'); }
    @IsTest static void viaMethod() { insert new Account(Name='viaMethod'); }
    @IsTest static void restored() { insert new Account(Name='restored'); }
    @IsTest static void readFirst() { insert new Account(Name='readFirst'); }
    @IsTest static void readSecond() { insert new Account(Name='readSecond'); }
    @IsTest static void readThird() { insert new Account(Name='readThird'); }
    @IsTest static void threeArgs() { insert new Account(Name='threeArgs'); }
    @IsTest static void notEqual() { insert new Account(Name='notEqual'); }
    @IsTest static void compareText() { insert new Account(Name='compareText'); }
    @IsTest static void compareInt() { insert new Account(Name='compareInt'); }
    @IsTest static void greaterInt() { insert new Account(Name='greaterInt'); }
    @IsTest static void numericIdentity() { insert new Account(Name='numericIdentity'); }
    @IsTest static void directRead() { insert new Account(Name='directRead'); }
    @IsTest static void typedRead() { insert new Account(Name='typedRead'); }
    @IsTest static void plain() { insert new Account(Name='plain'); }
}
