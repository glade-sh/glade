@IsTest
private class TsgsTest {
  static void go(String name) { Account row = new Account(Name = name); insert row; System.assert(false, 'OBS|' + [SELECT Description FROM Account WHERE Id = :row.Id].Description); }
  @IsTest static void mRead() { go('mRead'); }
  @IsTest static void mAssign() { go('mAssign'); }
  @IsTest static void mCount() { go('mCount'); }
  @IsTest static void mCollect() { go('mCollect'); }
  @IsTest static void mField() { go('mField'); }
  @IsTest static void mReplace() { go('mReplace'); }
  @IsTest static void mParam() { go('mParam'); }
  @IsTest static void mClass() { go('mClass'); }
  @IsTest static void mStatic() { go('mStatic'); }
  @IsTest static void mLoop() { go('mLoop'); }
  @IsTest static void mBind() { go('mBind'); }
  @IsTest static void mSeen() { go('mSeen'); }
}
