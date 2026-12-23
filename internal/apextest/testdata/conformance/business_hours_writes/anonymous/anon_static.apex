String r='ok'; try { BusinessHours b=[SELECT Id, Name FROM BusinessHours WHERE IsDefault = true LIMIT 1]; update b; } catch(Exception p) { r=R4Bh.esc(p); } R4Bh.done(r);
