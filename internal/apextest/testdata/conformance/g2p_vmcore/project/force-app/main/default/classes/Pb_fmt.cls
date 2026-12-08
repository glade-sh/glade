public class Pb_fmt {

    public static String run() {
        List<String> out = new List<String>();

        List<Object> nl = null;
        try { out.add('quoteNull=' + String.format('it\'\'s {0}', nl)); } catch (Exception e) { out.add('quoteNull=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('quotedPlaceholderNull=' + String.format('\'\'{0}\'\'', nl)); } catch (Exception e) { out.add('quotedPlaceholderNull=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('singleQuoteNull=' + String.format('a\'b {0}', nl)); } catch (Exception e) { out.add('singleQuoteNull=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('negativeNull=' + String.format('{-1}', nl)); } catch (Exception e) { out.add('negativeNull=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('negativeList=' + String.format('{-1}', new List<Object>{'a'})); } catch (Exception e) { out.add('negativeList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('negativeZeroList=' + String.format('{0}{-1}', new List<Object>{'a'})); } catch (Exception e) { out.add('negativeZeroList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('doubledList=' + String.format('\'\'{0}\'\' it\'\'s', new List<Object>{'a'})); } catch (Exception e) { out.add('doubledList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('doubledNullBrace=' + String.format('\'\'{0}\'\' {1}', nl)); } catch (Exception e) { out.add('doubledNullBrace=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('negativeSpaceNull=' + String.format('{ -1}', nl)); } catch (Exception e) { out.add('negativeSpaceNull=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('emptyListQuote=' + String.format('it\'\'s {0}', new List<Object>())); } catch (Exception e) { out.add('emptyListQuote=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('nullPattern=' + String.format(null, nl)); } catch (Exception e) { out.add('nullPattern=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
