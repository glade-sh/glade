@IsTest private class HpTest {
    @IsTest static void t_direct_found() { HpKit.old('Ho67_main', 'q'); }
    @IsTest static void t_direct_none() { HpKit.old('Ho67_main', 'never'); }
    @IsTest static void t_sub_found() { HpKit.old('Ho67_new', 'q'); }
    @IsTest static void t_sub_none() { HpKit.old('Ho67_new', 'never'); }
    @IsTest static void t_oldsub_found() { HpKit.old('Ho67_old', 'q'); }
    @IsTest static void t_oldsub_none() { HpKit.old('Ho67_old', 'never'); }
}
