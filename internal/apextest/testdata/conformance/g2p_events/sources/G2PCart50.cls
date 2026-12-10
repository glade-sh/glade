@IsTest private class G2PCart50 {

    private static String loadedCart() {
        CartExtension.Cart cart = CartExtension.CartTestUtil.createCart();
        return String.valueOf(CartExtension.CartTestUtil.getCart(cart.getId()).getId() == cart.getId());
    }

    @IsTest static void probe() {
        Map<String,String> vals = new Map<String,String>();
        try {
            vals.put('valid', loadedCart());
        } catch (Exception ex) {
            vals.put('valid', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('account15', String.valueOf(CartExtension.CartTestUtil.getCart('001aB00000CdeFg') != null));
        } catch (Exception ex) {
            vals.put('account15', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('account18', String.valueOf(CartExtension.CartTestUtil.getCart('001aB00000CdeFgQAJ') != null));
        } catch (Exception ex) {
            vals.put('account18', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('contact15', String.valueOf(CartExtension.CartTestUtil.getCart('003xY00000AbcDe') != null));
        } catch (Exception ex) {
            vals.put('contact15', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('contact18', String.valueOf(CartExtension.CartTestUtil.getCart('003xY00000AbcDeQAJ') != null));
        } catch (Exception ex) {
            vals.put('contact18', ex.getTypeName() + '|' + ex.getMessage());
        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
