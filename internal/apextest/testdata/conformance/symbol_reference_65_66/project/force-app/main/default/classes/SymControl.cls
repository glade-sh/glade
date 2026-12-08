@IsTest
class SymControl {
    // Trivial control: proves the deploy path and the scratch org are
    // healthy at BOTH saved APIs, so a probe compile failure is
    // attributable to the probed symbol, not the run.
    @IsTest
    static void orgIsAlive() {
        Integer n = [SELECT COUNT() FROM ApexClass LIMIT 500];
        System.assert(false, 'SYM_OBS|control=alive|apexClasses=' + n);
    }
}
