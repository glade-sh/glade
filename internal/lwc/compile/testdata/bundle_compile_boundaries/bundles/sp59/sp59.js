import { LightningElement } from 'lwc';

// G-59-60-05 (LWC API Version 60.0 section): API 60 uses native JavaScript
// object spread/rest instead of Babel transpilation. Identical source is
// saved at bundle API 59.0 and 60.0; the deploy records compile acceptance.
export default class Sp59 extends LightningElement {
    sample() {
        const original = { a: 1, b: 2 };
        const copy = { ...original, c: 3 };
        const { a, ...rest } = copy;
        return { a, rest };
    }
}
