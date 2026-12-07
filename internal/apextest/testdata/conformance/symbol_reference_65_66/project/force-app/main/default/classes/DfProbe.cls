@IsTest
class DfProbe {
    // C-apex-65-66-111: the API 65 Apex Reference Guide documents the
    // Database.DeleteFilter enum; the 66/67/68 guides drop it. The capture
    // records whether a class saved at 65.0 still resolves the symbol and
    // whether one saved at 66.0 does. No expected answer is baked in.
    @IsTest
    static void t() {
        Database.DeleteFilter f = Database.DeleteFilter.NO_FILTER;
        System.debug('DF=' + f);
    }
}
