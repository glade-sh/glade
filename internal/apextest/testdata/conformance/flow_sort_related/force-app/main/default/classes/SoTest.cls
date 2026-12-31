@IsTest private class SoTest {
    @IsTest static void t_sort_Txt_AF() { SoKit.items('Txt_AF'); }
    @IsTest static void t_sort_Txt_AL() { SoKit.items('Txt_AL'); }
    @IsTest static void t_sort_Txt_DF() { SoKit.items('Txt_DF'); }
    @IsTest static void t_sort_Txt_DL() { SoKit.items('Txt_DL'); }
    @IsTest static void t_sort_Num_AF() { SoKit.items('Num_AF'); }
    @IsTest static void t_sort_Num_AL() { SoKit.items('Num_AL'); }
    @IsTest static void t_sort_Num_DF() { SoKit.items('Num_DF'); }
    @IsTest static void t_sort_Num_DL() { SoKit.items('Num_DL'); }
    @IsTest static void t_sort_Day_AF() { SoKit.items('Day_AF'); }
    @IsTest static void t_sort_Day_AL() { SoKit.items('Day_AL'); }
    @IsTest static void t_sort_Day_DF() { SoKit.items('Day_DF'); }
    @IsTest static void t_sort_Day_DL() { SoKit.items('Day_DL'); }
    @IsTest static void t_sort_Pick_AF() { SoKit.items('Pick_AF'); }
    @IsTest static void t_sort_Pick_AL() { SoKit.items('Pick_AL'); }
    @IsTest static void t_sort_Pick_DF() { SoKit.items('Pick_DF'); }
    @IsTest static void t_sort_Pick_DL() { SoKit.items('Pick_DL'); }
    @IsTest static void t_sort_Box_AF() { SoKit.items('Box_AF'); }
    @IsTest static void t_sort_Box_AL() { SoKit.items('Box_AL'); }
    @IsTest static void t_sort_Box_DF() { SoKit.items('Box_DF'); }
    @IsTest static void t_sort_Box_DL() { SoKit.items('Box_DL'); }
    @IsTest static void t_sort_two_NumA_TxtD() { SoKit.items('two_NumA_TxtD'); }
    @IsTest static void t_sort_two_PickA_NumA() { SoKit.items('two_PickA_NumA'); }
    @IsTest static void t_sort_limit2() { SoKit.items('limit2'); }
    @IsTest static void t_sort_limit10() { SoKit.items('limit10'); }
    @IsTest static void t_sort_copy_sorted() { SoKit.items('copy_sorted'); }
    @IsTest static void t_sort_copy_source() { SoKit.items('copy_source'); }
    @IsTest static void t_sort_none() { SoKit.items('none'); }
    @IsTest static void t_sort_emptyCollection() { SoKit.items('emptyCollection'); }
    @IsTest static void t_del_create_n1() { SoKit.rel('del_create', 'insert', 1, 'own'); }
    @IsTest static void t_del_create_n3() { SoKit.rel('del_create', 'insert', 3, 'own'); }
    @IsTest static void t_del_update_n1() { SoKit.rel('del_update', 'update', 1, 'own'); }
    @IsTest static void t_del_update_n3() { SoKit.rel('del_update', 'update', 3, 'own'); }
    @IsTest static void t_rel_par_update_n1() { SoKit.rel('rel_par_update', 'update', 1, 'own'); }
    @IsTest static void t_rel_par_update_n3() { SoKit.rel('rel_par_update', 'update', 3, 'own'); }
    @IsTest static void t_rel_par_update_none() { SoKit.rel('rel_par_update', 'update', 1, 'none'); }
    @IsTest static void t_rel_par_update_n3_sameParent() { SoKit.rel('rel_par_update', 'update', 3, 'same'); }
    @IsTest static void t_rel_par_delete_n1() { SoKit.rel('rel_par_delete', 'delete', 1, 'own'); }
    @IsTest static void t_rel_par_delete_n3() { SoKit.rel('rel_par_delete', 'delete', 3, 'own'); }
    @IsTest static void t_rel_par_delete_none() { SoKit.rel('rel_par_delete', 'delete', 1, 'none'); }
    @IsTest static void t_rel_par_delete_n3_sameParent() { SoKit.rel('rel_par_delete', 'delete', 3, 'same'); }
    @IsTest static void t_rel_parF_update_n1() { SoKit.rel('rel_parF_update', 'update', 1, 'own'); }
    @IsTest static void t_rel_parF_update_n3() { SoKit.rel('rel_parF_update', 'update', 3, 'own'); }
    @IsTest static void t_rel_parF_update_none() { SoKit.rel('rel_parF_update', 'update', 1, 'none'); }
    @IsTest static void t_rel_parF_update_n3_sameParent() { SoKit.rel('rel_parF_update', 'update', 3, 'same'); }
    @IsTest static void t_rel_parF_delete_n1() { SoKit.rel('rel_parF_delete', 'delete', 1, 'own'); }
    @IsTest static void t_rel_parF_delete_n3() { SoKit.rel('rel_parF_delete', 'delete', 3, 'own'); }
    @IsTest static void t_rel_parF_delete_none() { SoKit.rel('rel_parF_delete', 'delete', 1, 'none'); }
    @IsTest static void t_rel_parF_delete_n3_sameParent() { SoKit.rel('rel_parF_delete', 'delete', 3, 'same'); }
    @IsTest static void t_rel_kids_update_n1() { SoKit.rel('rel_kids_update', 'update', 1, 'own'); }
    @IsTest static void t_rel_kids_update_n3() { SoKit.rel('rel_kids_update', 'update', 3, 'own'); }
    @IsTest static void t_rel_kids_update_none() { SoKit.rel('rel_kids_update', 'update', 1, 'none'); }
    @IsTest static void t_rel_kids_delete_n1() { SoKit.rel('rel_kids_delete', 'delete', 1, 'own'); }
    @IsTest static void t_rel_kids_delete_n3() { SoKit.rel('rel_kids_delete', 'delete', 3, 'own'); }
    @IsTest static void t_rel_kids_delete_none() { SoKit.rel('rel_kids_delete', 'delete', 1, 'none'); }
    @IsTest static void t_rel_kidsF_update_n1() { SoKit.rel('rel_kidsF_update', 'update', 1, 'own'); }
    @IsTest static void t_rel_kidsF_update_n3() { SoKit.rel('rel_kidsF_update', 'update', 3, 'own'); }
    @IsTest static void t_rel_kidsF_update_none() { SoKit.rel('rel_kidsF_update', 'update', 1, 'none'); }
    @IsTest static void t_rel_kidsF_delete_n1() { SoKit.rel('rel_kidsF_delete', 'delete', 1, 'own'); }
    @IsTest static void t_rel_kidsF_delete_n3() { SoKit.rel('rel_kidsF_delete', 'delete', 3, 'own'); }
    @IsTest static void t_rel_kidsF_delete_none() { SoKit.rel('rel_kidsF_delete', 'delete', 1, 'none'); }
    @IsTest static void t_rel_kids_create_n1() { SoKit.rel('rel_kids_create', 'insert', 1, 'own'); }
    @IsTest static void t_rel_kids_create_n3() { SoKit.rel('rel_kids_create', 'insert', 3, 'own'); }
    @IsTest static void t_rel_kids_create_none() { SoKit.rel('rel_kids_create', 'insert', 1, 'none'); }
    @IsTest static void t_rel_par_create_n1() { SoKit.rel('rel_par_create', 'insert', 1, 'own'); }
    @IsTest static void t_rel_par_create_n3() { SoKit.rel('rel_par_create', 'insert', 3, 'own'); }
    @IsTest static void t_rel_par_create_none() { SoKit.rel('rel_par_create', 'insert', 1, 'none'); }
    @IsTest static void t_rel_par_create_n3_sameParent() { SoKit.rel('rel_par_create', 'insert', 3, 'same'); }
}
