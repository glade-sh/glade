import { LightningElement } from 'lwc';

// Render-leg probe for the object spread boundary (bundle API 59.0):
// identical source using object spread/rest. The observation is the
// served compiled module (Babel helpers vs native spread) plus the value
// the expression computes.
export default class RtSp59 extends LightningElement {
    observed = 'pending';
    result = '';
    async renderedCallback() {
        if (this.observed !== 'pending') { return; }
        const original = { a: 1, b: 2 };
        const copy = { ...original, c: 3 };
        const { a, ...rest } = copy;
        this.result = JSON.stringify({ a: a, rest: rest });
        const entries = (performance.getEntriesByType('resource') || []).map(function (e) { return e.name; });
        const own = entries.filter(function (u) { return u.toLowerCase().indexOf('rtsp59') !== -1; });
        let shape = 'no-module-url';
        if (own.length) {
            try {
                const src = await (await fetch(own[own.length - 1])).text();
                shape = JSON.stringify({
                    url: own[own.length - 1].split('/').pop(),
                    babelObjectSpread: /objectSpread|_extends|babelHelpers/.test(src),
                    nativeSpread: /\.\.\.(original|rest|[a-zA-Z])/.test(src)
                });
            } catch (e) { shape = 'FETCH_ERROR:' + e; }
        }
        this.observed = shape;
    }
}
