String o = '';

        List<Datetime> ds = new List<Datetime>{ Datetime.newInstanceGmt(1582,10,14,23,30,0), Datetime.newInstanceGmt(1582,10,10,12,0,0) };
        List<String> zs = new List<String>{ 'GMT', 'Pacific/Kiritimati', 'Pacific/Pago_Pago', 'Asia/Kolkata', 'America/Los_Angeles', 'Europe/Berlin' };
        String pat = 'EEEE|EEE|E|u|yyyy-MM-dd HH:mm';
        for (Datetime d : ds) {
            String k = d.formatGmt('yyyy-MM-dd HH:mm');
            try { o += 'h1.' + k + '.local=' + d.format(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.local=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.gmt=' + d.formatGmt(pat) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.gmt=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            try { o += 'h1.' + k + '.plain=' + d.format() + '\n'; } catch (Exception e) { o += 'h1.' + k + '.plain=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            for (String z : zs) {
                try { o += 'h1.' + k + '.' + z + '=' + d.format(pat, z) + '\n'; } catch (Exception e) { o += 'h1.' + k + '.' + z + '=EX ' + e.getTypeName() + ': ' + e.getMessage() + '\n'; }
            }
        }
System.assert(false, 'R|' + o);
