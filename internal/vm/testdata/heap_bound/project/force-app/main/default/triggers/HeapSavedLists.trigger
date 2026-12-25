trigger HeapSavedLists on Campaign (before insert, before update) { HeapSavedLists.onSave(); }
