trigger G2PDmlReject on Account (before insert) { for(Account row : Trigger.new) if(row.Name=='g2p-validation') row.addError('g2p validation'); }
