import { LightningElement } from 'lwc';

// Render-leg probe for the this.hostElement / this.style boundary
// (bundle API 61.0). renderedCallback records what the component actually
// observes at runtime; the template renders the record.
export default class RtHs50 extends LightningElement {
    observed = 'pending';
    renderedCallback() {
        if (this.observed !== 'pending') { return; }
        let probe;
        try {
            const host = this.hostElement;
            let queried = 'no-host';
            if (host) { queried = String(host.querySelector('p') !== null); }
            probe = JSON.stringify({
                hostType: typeof host,
                hostIsElement: Boolean(host) && host instanceof Element,
                hostQueried: queried,
                styleType: typeof this.style
            });
        } catch (e) {
            probe = 'THREW:' + e;
        }
        this.observed = probe;
    }
}
