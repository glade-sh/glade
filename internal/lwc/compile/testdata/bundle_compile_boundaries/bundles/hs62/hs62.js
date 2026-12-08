import { LightningElement } from 'lwc';

// G-61-62-05: API 62 release notes expose this.hostElement and this.style
// "In LWC API version 62.0 and later". Identical source is saved at bundle
// API 61.0 and 62.0; only the .js-meta.xml apiVersion differs. The
// observation is deploy/compile acceptance - no expected answer is baked in.
export default class Hs62 extends LightningElement {
    renderedCallback() {
        const host = this.hostElement;
        if (host) { host.querySelector('p'); }
        if (this.style) { this.style.color = 'red'; }
    }
}
