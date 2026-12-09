trigger G2pT20 on Account (before insert) { for(Account a : Trigger.new) if(a.Name=='G2p113-construct') a.Description = new G2pItem22().pair() + new G2pItem23().pair() + new G2pItem24().pair(); }
