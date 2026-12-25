@IsTest
private class HeapRepeatInheritsTest extends HeapRepeatBase {
    @IsTest static void throughAParent() { new HeapRepeatInheritsTest().build(); }
}
