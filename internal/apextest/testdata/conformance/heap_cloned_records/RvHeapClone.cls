@isTest private class RvHeapClone {
 @isTest static void a0(){Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a1(){Account a=new Account(Name='q',Description='x'.repeat(5000));Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a2(){Account a=new Account(Name='q',Description='x'.repeat(5000));Account b=a.clone();Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a3(){Account a=new Account(Name='q',Description='x'.repeat(5000));Account b=a.clone(false,true);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a4(){Account a=new Account(Name='q',Description='x'.repeat(5000));Account b=a.clone(false,false);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a5(){Account a=new Account(Name='q',Description='x'.repeat(5000));Account b=new Account(Name='q',Description=a.Description);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a6(){String s='x'.repeat(5000);Account a=new Account(Name='q',Description=s);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void a7(){String s='x'.repeat(5000);Account a=new Account(Name='q',Description=s);Account b=new Account(Name='q',Description=s);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void b0(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void b1(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));List<Account> m=l.deepClone();Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void b2(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));List<Account> m=l.deepClone(false,false,false);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void b3(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));List<Account> m=l.clone();Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void b4(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));l.addAll(l.deepClone());Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void b5(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));List<Account> m=l.deepClone();List<Account> k=l.deepClone();Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void c0(){insert new Account(Name='q',Description='x'.repeat(5000));Account a=[SELECT Id,Name,Description FROM Account];Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void c1(){insert new Account(Name='q',Description='x'.repeat(5000));Account a=[SELECT Id,Name,Description FROM Account];Account b=a.clone(false,true);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void d0(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));insert l;Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
 @isTest static void d1(){List<Account> l=new List<Account>();for(Integer i=0;i<10;i++)l.add(new Account(Name='q',Description='x'.repeat(5000)+i));insert l;List<Account> m=l.deepClone(true,true,true);Integer n=Limits.getHeapSize();System.assert(false,'H|'+n);}
}
